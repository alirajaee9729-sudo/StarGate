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
    <link rel="stylesheet" href="asset/css/opengate-theme.css?v=20261222i">
    <script src="asset/js/popper.min.js"></script>
    <script src="asset/js/bootstrap.bundle.min.js"></script>
    <script src="asset/js/jquery-3.7.1.js"></script>
    <link type="text/css" rel="stylesheet" href="asset/css/jalalidatepicker.css" />
    <script type="text/javascript" src="asset/js/jalalidatepicker.js"></script>
    <script src="asset/js/jquery-ui.js"></script>
    <!-- <script src="asset/js/persiannumber.js"></script> -->
    <script src="asset/js/notify.js"></script>
    <script src="asset/js/persian-date.min.js"></script>
    <script src="asset/js/persian-datepicker.js"></script>
    <link rel="preconnect" href="https://fonts.googleapis.com">
    <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
    <link href="https://fonts.googleapis.com/css2?family=Kanit:ital,wght@0,100;0,200;0,300;0,400;0,500;0,600;0,700;0,800;0,900;1,100;1,200;1,300;1,400;1,500;1,600;1,700;1,800;1,900&display=swap" rel="stylesheet">
    <title>{$title|replace:'StarFast':$brand.name|replace:'OpenGate':$brand.name|replace:'OVL':$brand.name|escape:'html'}</title>
    <script>
      $(document).ready(function() {
          $(".nav-item a").each(function(){
            var link_page = $(this).attr('href');
            if(link_page == $(location).attr('pathname')){
              $(this).addClass("nav-link active");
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