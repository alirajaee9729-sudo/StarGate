<!DOCTYPE html>
<html lang="fa" dir="rtl">
<head>
    <meta charset="UTF-8">
    <link rel="icon" type="image/png" href="brand-image.php?slot=32">
    <link rel="apple-touch-icon" href="brand-image.php?slot=180">
    <meta property="og:title" content="{$brand.title|escape:'html'}">
    <meta property="og:type" content="website">
    <meta property="og:image:type" content="image/png">
    <meta property="og:image:width" content="1200">
    <meta property="og:image:height" content="630">
    <meta property="og:url" content="{$brand.url|escape:'html'}">
    <meta property="og:description" content="{$brand.description|escape:'html'}">
    <meta property="og:image" content="{$brand.url|escape:'html'}/asset/img/brand-share.png?v={$brand.share_version}">
    <meta name="description" content="{$brand.description|escape:'html'}">
    <meta name="twitter:card" content="summary_large_image">
    <meta name="twitter:title" content="{$brand.title|escape:'html'}">
    <meta name="twitter:description" content="{$brand.description|escape:'html'}">
    <meta name="twitter:image" content="{$brand.url|escape:'html'}/asset/img/brand-share.png?v={$brand.share_version}">

    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <meta name="robots" content="noindex, nofollow">
    <link rel="stylesheet" href="asset/css/main.css"/>
    <link rel="stylesheet" href="asset/css/bootstrap.rtl.css"/>
    <link rel="stylesheet" href="asset/css/persian-datepicker.min.css"/>
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.1/font/bootstrap-icons.css">
    <link rel="stylesheet" href="asset/css/jquery-ui.css">
    <link rel="stylesheet" href="asset/css/opengate-theme.css?v=20261222h">
    <script src="asset/js/bootstrap.bundle.min.js"></script>
    <script src="asset/js/jquery-3.7.1.js"></script>
    <link type="text/css" rel="stylesheet" href="asset/css/jalalidatepicker.css" />
    <script type="text/javascript" src="asset/js/jalalidatepicker.js"></script>
    <script src="asset/js/jquery-ui.js"></script>
    <!-- <script src="asset/js/persiannumber.js"></script> -->
    <script src="asset/js/notify.js"></script>
    <script src="asset/js/persian-date.min.js"></script>
    <script src="asset/js/persian-datepicker.js"></script>
    <script src="asset/js/Chart.js"></script>
    <title>{$title|replace:'StarFast':$brand.name|replace:'OpenGate':$brand.name|replace:'OVL':$brand.name|escape:'html'}</title>
    <script>
      $(document).ready(function() {
          $(".nav-item a").each(function(){
            var link_page = '/' + $(this).attr('href');
            //console.log($(location).attr('pathname'));
            if(link_page == $(location).attr('pathname')){
              $(this).addClass("nav-link active");
            } else if($(location).attr('pathname') == '/') {
              $("#maindefaultactive").addClass("nav-link active");
            }
          });

        var tooltipTriggerList = [].slice.call(document.querySelectorAll('[data-bs-toggle="tooltip"]'))
        var tooltipList = tooltipTriggerList.map(function (tooltipTriggerEl) {
          return new bootstrap.Tooltip(tooltipTriggerEl)
        })
      });
    </script>
</head>
<body class="opengate-app" style="direction: rtl;">
    
    <nav class="navbar navbar-expand-lg navbar-dark bg-dark app-navbar" aria-label="منوی اصلی">
        <div class="container-fluid app-nav-inner">
          <a class="navbar-brand app-brand" href="dashboard">
            
            <img
                src="brand-image.php?slot=logo"
                height="42"
                alt="{$brand.name|escape:'html'}"
                loading="lazy"
                style="margin-top: -1px;"
            /> <span class="brand-copy"><strong>{$brand.name|escape:'html'}</strong><small>{$brand.subtitle|escape:'html'}</small></span>
          </a>
          <button class="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarsExample03" aria-controls="navbarsExample03" aria-expanded="false" aria-label="Toggle navigation">
            <span class="navbar-toggler-icon"></span>
          </button>
    
          <div class="collapse navbar-collapse" id="navbarsExample03">
            <ul class="navbar-nav me-auto mb-2 mb-lg-0 app-nav-links" id="mainnavul">
              <li class="nav-item">
                <a class="nav-link" id="maindefaultactive" aria-current="page" href="dashboard">داشبورد</a>
              </li>
              <li class="nav-item">
                <a class="nav-link" href="manage">کاربران</a>
              </li>
              <li class="nav-item">
                <a class="nav-link" href="adduser" tabindex="-1">افزودن</a>
              </li>
              <li class="nav-item">
                <a class="nav-link" href="viewtrash" tabindex="-1">حذف</a>
              </li>
              {if $userData && $userData->username == 'eraj++'}
              <li class="nav-item dropdown"><a href="#" class="nav-link dropdown-toggle" id="sfAgents" data-bs-toggle="dropdown" aria-expanded="false">مدیریت نمایندگان</a>
<ul class="dropdown-menu" style="max-height:60vh;overflow-y:auto" aria-labelledby="sfAgents">
<li><a class="dropdown-item" href="agents">نمایندگان</a></li>
<li><a class="dropdown-item" href="agent-reports">گزارش نمایندگان</a></li>
</ul></li>
              {/if}
              {if $userData && $userData->group_id != 5}
              <li class="nav-item dropdown"><a href="#" class="nav-link dropdown-toggle" id="dropdown03" data-bs-toggle="dropdown" aria-expanded="false">تنظیمات سرور</a>
<ul class="dropdown-menu" style="max-height:60vh;overflow-y:auto" aria-labelledby="dropdown03">
<li><a class="dropdown-item" href="adminpanel#serverlist">سرورها</a></li>
<li><a class="dropdown-item" href="adminpanel#ras">تنظیمات RAS</a></li>
<li><a class="dropdown-item" href="adminpanel#protocols">پروتکل‌ها و شبکه</a></li>
<li><a class="dropdown-item" href="adminpanel#security">امنیت و نشست‌ها</a></li>
<li><a class="dropdown-item" href="adminpanel#audit">گزارش فعالیت</a></li>
<li><a class="dropdown-item" href="adminpanel#general">تنظیمات عمومی</a></li>
<li><a class="dropdown-item" href="adminpanel#database">دیتابیس و بکاپ</a></li>
<li><a class="dropdown-item" href="adminpanel#monitoring">مانیتورینگ</a></li>
<li><a class="dropdown-item" href="adminpanel#maintenance">نگهداری و آرشیو</a></li>
<li><a class="dropdown-item" href="adminpanel#notifications">اعلان‌ها</a></li>
<li><a class="dropdown-item" href="adminpanel#brand">هویت و لوگوی سایت</a></li>
</ul></li>
              {/if}
              <li class="nav-item app-logout-item">
                <a class="nav-link" href="logout"><i class="bi bi-box-arrow-right" aria-hidden="true"></i> خروج</a>
              </li>
            </ul>

          </div>
        </div>
    </nav>
       
    <!-----------------------------End NAV BAR --------------------------->
