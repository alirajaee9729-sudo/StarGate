{include file="global/headerOnly.tpl"}

<section class="vh-100" style="background-color: #ffc152;">
    <div class="container py-5 h-100">
      <div class="row d-flex justify-content-center align-items-center h-100">
        <div class="col col-xl-10">
          <div class="card" style="border-radius: 1rem;">
            <div class="row g-0">
              <div class="col-md-6 col-lg-5 d-none d-md-flex align-items-center justify-content-center" style="min-height:320px;align-self:stretch;text-align:center;">
                <img src="brand-image.php?slot=logo"
                  alt="{$brand.name|escape:'html'}" class="img-fluid login-brand-image" loading="eager" />
              </div>
              <div class="col-md-6 col-lg-7 d-flex align-items-center">
                <div class="card-body p-4 p-lg-5 text-black">
  
                  <form>
  
                    <div class="d-flex align-items-center mb-3 pb-1">
                     <i class="bi bi-box-arrow-in-left me-3" style="color: #f7ba12;font-size: 2.5rem;"></i>
                      <!-- <span class="h1 fw-bold mb-0"></span> -->
                     <span class="h1 mb-0 kanit-black">{$brand.name|escape:'html'}</span>
                      <!-- <img src="asset/img/opengate-final-logo.png" class="img-fluid" alt="logo" /> -->
                    </div>
  
                    <h5 class="fw-normal mb-3 pb-3">ورود به اکانت</h5>
                    <div id="form_login_step1">
                        <div class="form-outline mb-4">
                            <input type="text" id="tel" name="username" inputmode="text" autocomplete="username" autocapitalize="none" spellcheck="false" class="form-control form-control-lg" />
                            <label class="form-label" for="tel">نام کاربری</label>
                        </div>
    
                        <div class="form-outline mb-4">
                            <input type="password" id="password" class="form-control form-control-lg" style="direction: ltr;"/>
                            <label class="form-label" for="password">کلمه عبور</label>
                        </div>
                        
                        <div class="pt-1 mb-4 d-grid gap-2">
                            <button class="btn btn-dark btn-lg btn-block" type="button" id="loginbtn">ورود</button>
                        </div>
                    </div>

                    <div id="form_login_step2" style="display: none;">
                        <div class="form-outline mb-4">
                            <input type="text" maxlength="4" id="otp" style="direction: rtl;border-bottom: 0;border-bottom-left-radius: 0;border-bottom-right-radius: 0;" class="form-control form-control-lg"  placeholder="ورود رمز یکبار مصرف"/>
                            <div id="timer1"></div>
                        </div>
                        
                        <div class="pt-1 mb-4 d-grid gap-2" id="btndivstep2">
                            <button class="btn btn-dark btn-lg btn-block apply-otp-btn" type="button" id="otpsend">تایید رمز یکبار مصرف</button>
                            <input type="hidden" id="getusername" value="">
                        </div>
                    </div>
                    

                    
                  </form>
  
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </section>
  
        
<script src="asset/js/jquery.progressBarTimer.js"></script>
  {literal}
<script>
  $(document).ready(function() {

    

});
</script>
{/literal}



<script src="asset/js/login.js"></script>
{include file="global/footer.tpl"}



