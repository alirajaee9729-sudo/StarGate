"""Run shadow integration tests against disposable, Unix-socket-only services."""
import os
import pwd
import subprocess as sp
import sys
import tempfile
import time
from contextlib import ExitStack
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
MIGRATION = ROOT / "opengate/migrations/009_unified_session_control_plane.sql"
TESTS = {"nodeagent": "TestRadiusShadowSQL", "unifiedsession": "TestUnifiedSessionSQLIntegration"}
# Minimal synthetic prerequisites of migration 009 and the API's SQL lookups.
SCHEMA = """
CREATE DATABASE ovl_radius_fixture CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE ovl_radius_fixture;
CREATE TABLE ovl_server_registry (
 server_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin PRIMARY KEY,
 legacy_server_id INT, status VARCHAR(16)) ENGINE=InnoDB;
INSERT INTO ovl_server_registry VALUES ('223e4567-e89b-42d3-a456-426614174000',1,'active');
CREATE TABLE ovl_nodes (
 node_uuid CHAR(36) PRIMARY KEY, server_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin,
 slug VARCHAR(128), display_name VARCHAR(128), signing_public_key VARCHAR(128),
 source_cidrs_json JSON, capabilities_json JSON, status VARCHAR(16)) ENGINE=InnoDB;
CREATE TABLE users (id BIGINT PRIMARY KEY, profile_name VARCHAR(128), onsession INT);
INSERT INTO users VALUES (42,'shadow-user',3);
CREATE USER 'ovl_fixture'@'localhost';
GRANT SELECT, INSERT, UPDATE, DELETE ON ovl_radius_fixture.* TO 'ovl_fixture'@'localhost';
"""


def stop(child):
    if child.poll() is None:
        child.terminate()
        try:
            child.wait(timeout=10)
        except sp.TimeoutExpired:
            child.kill()
            child.wait()


def verify_restore(client, opts):
    """Round-trip only the disposable schema on the worker's private socket."""
    source = "ovl_radius_fixture"
    restored = "ovl_radius_restored"
    local = dict(opts, stdout=sp.PIPE, check=True, timeout=20)
    dump = ["mariadb-dump", *client[1:], "--single-transaction", "--skip-comments",
            "--skip-dump-date", "--order-by-primary", "--hex-blob", "--skip-add-drop-table"]
    original = sp.run(dump + [source], **local).stdout
    if not original:
        raise RuntimeError("empty fixture dump")
    sp.run(client + ["-e", "CREATE DATABASE ovl_radius_restored CHARACTER SET utf8mb4 "
                     "COLLATE utf8mb4_unicode_ci"], **local)
    sp.run(client + [restored], input=original, **local)
    if original != sp.run(dump + [restored], **local).stdout:
        raise RuntimeError("restored schema or data differs from source")
    query = """SELECT COUNT(*),COUNT(DISTINCT protocol),SUM(state='stopped'),
               (SELECT COUNT(*) FROM ovl_unified_event_ledger WHERE processing_status='applied')
               FROM ovl_unified_shadow_sessions"""
    counts = sp.run(client + ["-BN", restored, "-e", query], **local).stdout.split()
    if counts != [b"8", b"5", b"8", b"24"]:
        raise RuntimeError(f"unexpected restored session counts {counts}")
    print("Restore verified: 5 protocols, 8 stopped sessions, 24 applied events")


def exercise(binaries):
    if os.geteuid() == 0:
        raise SystemExit("fixture services require a non-root account")
    user = pwd.getpwuid(os.geteuid()).pw_name
    os.umask(0o077)
    with tempfile.TemporaryDirectory(prefix="ovl-radius-", dir="/tmp") as tmp, ExitStack() as stack:
        base = Path(tmp)
        env = dict(PATH="/usr/sbin:/usr/bin:/sbin:/bin", HOME=tmp, TMPDIR=tmp, GOMAXPROCS="2")
        db = base / "db.sock"
        cache = base / "cache.sock"
        log = stack.enter_context((base / "fixture.log").open("w+"))
        opts = dict(cwd=tmp, env=env, stdout=log, stderr=sp.STDOUT)
        data = "--datadir=" + tmp + "/data"
        try:
            sp.run(["mariadb-install-db", "--no-defaults", data, "--skip-test-db",
                    "--auth-root-authentication-method=socket", "--auth-root-socket-user=" + user],
                   check=True, timeout=30, **opts)
            sql = sp.Popen(["mariadbd", "--no-defaults", data, "--skip-networking",
                            "--socket=" + str(db), "--pid-file=" + tmp + "/db.pid",
                            "--tmpdir=" + tmp, "--innodb-buffer-pool-size=32M",
                            "--key-buffer-size=4M", "--max-connections=115"], **opts)
            stack.callback(stop, sql)
            redis = sp.Popen(["redis-server", "--port", "0", "--unixsocket", str(cache),
                              "--unixsocketperm", "700", "--dir", tmp, "--save", "",
                              "--appendonly", "no", "--daemonize", "no"], **opts)
            stack.callback(stop, redis)
            client = ["mariadb", "--no-defaults", "--protocol=socket", "--socket=" + str(db),
                      "--user=" + user]
            for _ in range(150):
                if sql.poll() is not None or redis.poll() is not None:
                    raise RuntimeError("fixture process exited early")
                if db.is_socket() and cache.is_socket() and sp.run(
                        client + ["-e", "SELECT 1"], timeout=3, **opts).returncode == 0:
                    break
                time.sleep(0.1)
            else:
                raise TimeoutError("fixture sockets did not become ready")
            sp.run(client, input=SCHEMA + (binaries / "009.sql").read_text(),
                   text=True, timeout=15, check=True, **opts)
        except Exception:
            log.seek(0)
            print(log.read()[-1800:], file=sys.stderr)
            raise
        for package, test in TESTS.items():
            settings = ({"OVL_RADIUS_FIXTURE_DIR": tmp} if package == "nodeagent" else
                        {"OVL_TEST_MYSQL_DSN": f"ovl_fixture@unix({db})/ovl_radius_fixture"})
            sp.run([binaries / package, "-test.run", "^" + test + "$", "-test.v",
                    "-test.timeout=55s"], cwd=tmp, env={**env, **settings}, check=True, timeout=60)
        sp.run(["php", binaries / "panel.php"], cwd=tmp, check=True, timeout=15,
               env={**env, "OVL_PANEL_TEST_DIR": tmp})
        verify_restore(client, opts)


def build_and_run():
    with tempfile.TemporaryDirectory(prefix="ovl-radius-bin-", dir="/tmp") as tmp:
        binaries = Path(tmp)
        for package in TESTS:
            sp.run(["go", "test", "-race", "-c", "-o", binaries / package, "./internal/" + package],
                   cwd=ROOT, check=True, timeout=180)
            (binaries / package).chmod(0o755)
        (binaries / "009.sql").write_bytes(MIGRATION.read_bytes() + b"\n" +
            (ROOT / "opengate/migrations/010_panel_preferences.sql").read_bytes())
        for path in ["php/PanelSettings.php", "tests/panel.php"]:
            target = binaries / Path(path).name
            target.write_bytes((ROOT / "opengate" / path).read_bytes())
            target.chmod(0o644)
        if os.geteuid() == 0:
            # Drop privileges before starting either temporary service. The
            # parent retains ownership of the read-only binaries and schema.
            (binaries / "009.sql").chmod(0o644)
            (binaries / "runner.py").write_bytes(Path(__file__).read_bytes())
            (binaries / "runner.py").chmod(0o644)
            binaries.chmod(0o711)
            sp.run(["runuser", "-u", "nobody", "--", sys.executable, "-I",
                    binaries / "runner.py", "--worker"], cwd=tmp, check=True)
        else:
            exercise(binaries)


if __name__ == "__main__":
    if sys.argv[1:] == ["--worker"]:
        exercise(Path(__file__).resolve().parent)
    else:
        build_and_run()
