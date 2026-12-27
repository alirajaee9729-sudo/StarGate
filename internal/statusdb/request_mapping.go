package statusdb

import "ovl-rebuilt-api/internal/protocol"

// ConnectRequestFromWire maps the recovered ClientData fields to the legacy
// up_client arguments. DWARF confirms the first three string fields are
// ProfileName, Server and IP; dispatcher disassembly passes them in that order
// to handleUpClient and handleUpClientRadius. The legacy handler names its
// first argument username, so ProfileName is the username in this protocol.
func ConnectRequestFromWire(data protocol.ClientData) ConnectRequest {
	return ConnectRequest{
		Username:    data.ProfileName,
		ProfileName: data.ProfileName,
		Server:      data.Server,
		IP:          data.IP,
	}
}

// DisconnectRequestFromWire maps the same three string fields and the two
// int64 counters to handleDownClient. OpenVPN sends bytes; data_usage stores
// decimal MB, matching the panel display (MB / 1000 = GB).
func DisconnectRequestFromWire(data protocol.ClientData, dateUpdate, dateDisconnect int64) DisconnectRequest {
	return DisconnectRequest{
		Username:       data.ProfileName,
		ProfileName:    data.ProfileName,
		Server:         data.Server,
		IP:             data.IP,
		BR:             data.Br / 1000000,
		BS:             data.Bs / 1000000,
		DateUpdate:     dateUpdate,
		DateDisconnect: dateDisconnect,
	}
}
