// API Base URL
let apiBaseUrl = 'http://localhost:8080';

// Token storage
let accessToken = localStorage.getItem('accessToken') || '';
let refreshToken = localStorage.getItem('refreshToken') || '';

// Persian messages
const messages = {
    // Success messages
    registerSuccess: 'کد تایید با موفقیت ارسال شد',
    verifyOTPSuccess: 'ثبت‌نام با موفقیت انجام شد',
    loginSuccess: 'ورود با موفقیت انجام شد',
    sendOTPForLoginSuccess: 'کد تایید برای ورود با موفقیت ارسال شد',
    loginWithOTPSuccess: 'ورود با کد تایید با موفقیت انجام شد',
    logoutSuccess: 'خروج با موفقیت انجام شد',
    refreshSuccess: 'توکن با موفقیت تازه‌سازی شد',
    getProfileSuccess: 'دریافت اطلاعات کاربر با موفقیت انجام شد',
    changePasswordSuccess: 'رمز عبور با موفقیت تغییر یافت',
    adminChangePasswordSuccess: 'رمز عبور کاربر با موفقیت تغییر یافت',
    
    // Error messages
    registerFailed: 'ثبت‌نام ناموفق بود',
    verifyOTPFailed: 'تایید کد ناموفق بود',
    loginFailed: 'ورود ناموفق بود',
    sendOTPForLoginFailed: 'ارسال کد تایید برای ورود ناموفق بود',
    loginWithOTPFailed: 'ورود با کد تایید ناموفق بود',
    logoutFailed: 'خروج ناموفق بود',
    refreshFailed: 'تازه‌سازی توکن ناموفق بود',
    getProfileFailed: 'دریافت اطلاعات کاربر ناموفق بود',
    changePasswordFailed: 'تغییر رمز عبور ناموفق بود',
    adminChangePasswordFailed: 'تغییر رمز عبور کاربر ناموفق بود',
    error: 'خطا',
    processing: 'در حال پردازش...',
    refreshTokenRequired: 'توکن تازه‌سازی الزامی است',
    tokensRequired: 'هر دو توکن دسترسی و تازه‌سازی الزامی است',
    
    // Status messages
    connected: 'متصل',
    disconnected: 'قطع شده',
    checking: 'در حال بررسی...',
    notSet: 'تنظیم نشده'
};

// Helper function to get message from API response or use default
function getMessageFromResponse(data, defaultMessage) {
    if (data && data.messages && data.messages.length > 0) {
        return data.messages.join(', ');
    }
    return defaultMessage;
}

// Initialize
document.addEventListener('DOMContentLoaded', function() {
    // Update API URL input
    const apiUrlInput = document.getElementById('apiUrl');
    apiUrlInput.value = apiBaseUrl;
    
    // Load stored tokens
    updateTokenDisplay();
    
    // Check health
    checkHealth();
    
    // Set up form handlers
    document.getElementById('registerForm').addEventListener('submit', handleRegister);
    document.getElementById('verifyOTPForm').addEventListener('submit', handleVerifyOTP);
    document.getElementById('loginForm').addEventListener('submit', handleLogin);
    document.getElementById('sendOTPForLoginForm').addEventListener('submit', handleSendOTPForLogin);
    document.getElementById('loginWithOTPForm').addEventListener('submit', handleLoginWithOTP);
    document.getElementById('refreshForm').addEventListener('submit', handleRefresh);
    document.getElementById('getProfileForm').addEventListener('submit', handleGetProfile);
    document.getElementById('changePasswordForm').addEventListener('submit', handleChangePassword);
    document.getElementById('adminChangePasswordForm').addEventListener('submit', handleAdminChangePassword);
    document.getElementById('logoutForm').addEventListener('submit', handleLogout);
    
    // Update API URL on change
    apiUrlInput.addEventListener('change', function() {
        apiBaseUrl = this.value;
        checkHealth();
    });
});

// Check API health
async function checkHealth() {
    const statusEl = document.getElementById('healthStatus');
    try {
        const response = await fetch(`${apiBaseUrl}/health`);
        if (response.ok) {
            statusEl.textContent = messages.connected;
            statusEl.className = 'status connected';
        } else {
            throw new Error('Health check failed');
        }
    } catch (error) {
        statusEl.textContent = messages.disconnected;
        statusEl.className = 'status disconnected';
    }
}

// Handle Register
async function handleRegister(e) {
    e.preventDefault();
    const responseEl = document.getElementById('registerResponse');
    responseEl.innerHTML = `<div class="response">${messages.processing}</div>`;
    
    const mobileNumber = document.getElementById('registerMobileNumber').value;
    const nationalID = document.getElementById('registerNationalID').value;
    const password = document.getElementById('registerPassword').value;
    const birthDate = document.getElementById('registerBirthDate').value;
    const firstName = document.getElementById('registerFirstName').value;
    const lastName = document.getElementById('registerLastName').value;
    const email = document.getElementById('registerEmail').value;
    
    const requestBody = {
        mobile_number: mobileNumber,
        national_identity_code: nationalID,
        password: password,
        birth_date: birthDate
    };
    
    if (firstName) requestBody.first_name = firstName;
    if (lastName) requestBody.last_name = lastName;
    if (email) requestBody.email = email;
    
    try {
        const response = await fetch(`${apiBaseUrl}/api/v1/auth/register`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(requestBody)
        });
        
        const data = await response.json();
        
        if (response.ok && data.success) {
            // Auto-fill verify OTP form
            document.getElementById('verifyMobileNumber').value = mobileNumber;
            
            const message = getMessageFromResponse(data, messages.registerSuccess);
            responseEl.innerHTML = `
                <div class="response success">
                    <h3>✅ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        } else {
            const message = getMessageFromResponse(data, messages.registerFailed);
            responseEl.innerHTML = `
                <div class="response error">
                    <h3>❌ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        }
    } catch (error) {
        responseEl.innerHTML = `
            <div class="response error">
                <h3>❌ ${messages.error}</h3>
                <pre>${error.message}</pre>
            </div>
        `;
    }
}

// Handle Verify OTP
async function handleVerifyOTP(e) {
    e.preventDefault();
    const responseEl = document.getElementById('verifyOTPResponse');
    responseEl.innerHTML = `<div class="response">${messages.processing}</div>`;
    
    const mobileNumber = document.getElementById('verifyMobileNumber').value;
    const otpCode = document.getElementById('verifyOTPCode').value;
    
    try {
        const response = await fetch(`${apiBaseUrl}/api/v1/auth/verify-otp`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                mobile_number: mobileNumber,
                otp_code: otpCode
            })
        });
        
        const data = await response.json();
        
        if (response.ok && data.success) {
            const message = getMessageFromResponse(data, messages.verifyOTPSuccess);
            responseEl.innerHTML = `
                <div class="response success">
                    <h3>✅ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        } else {
            const message = getMessageFromResponse(data, messages.verifyOTPFailed);
            responseEl.innerHTML = `
                <div class="response error">
                    <h3>❌ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        }
    } catch (error) {
        responseEl.innerHTML = `
            <div class="response error">
                <h3>❌ ${messages.error}</h3>
                <pre>${error.message}</pre>
            </div>
        `;
    }
}

// Handle Login
async function handleLogin(e) {
    e.preventDefault();
    const responseEl = document.getElementById('loginResponse');
    responseEl.innerHTML = `<div class="response">${messages.processing}</div>`;
    
    const mobileNumber = document.getElementById('loginMobileNumber').value;
    const password = document.getElementById('loginPassword').value;
    
    try {
        const response = await fetch(`${apiBaseUrl}/api/v1/auth/login`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                mobile_number: mobileNumber,
                password: password
            })
        });
        
        const data = await response.json();
        
        if (response.ok && data.success) {
            // Store tokens
            if (data.object) {
                accessToken = data.object.access_token || '';
                refreshToken = data.object.refresh_token || '';
                localStorage.setItem('accessToken', accessToken);
                localStorage.setItem('refreshToken', refreshToken);
                updateTokenDisplay();
                
                // Auto-fill refresh token inputs
                document.getElementById('refreshToken').value = refreshToken;
                document.getElementById('logoutToken').value = refreshToken;
                document.getElementById('accessToken').value = accessToken;
                document.getElementById('profileAccessToken').value = accessToken;
                document.getElementById('changePasswordAccessToken').value = accessToken;
                document.getElementById('adminChangePasswordAccessToken').value = accessToken;
            }
            
            const message = getMessageFromResponse(data, messages.loginSuccess);
            responseEl.innerHTML = `
                <div class="response success">
                    <h3>✅ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        } else {
            const message = getMessageFromResponse(data, messages.loginFailed);
            responseEl.innerHTML = `
                <div class="response error">
                    <h3>❌ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        }
    } catch (error) {
        responseEl.innerHTML = `
            <div class="response error">
                <h3>❌ ${messages.error}</h3>
                <pre>${error.message}</pre>
            </div>
        `;
    }
}

// Handle Send OTP for Login
async function handleSendOTPForLogin(e) {
    e.preventDefault();
    const responseEl = document.getElementById('sendOTPForLoginResponse');
    responseEl.innerHTML = `<div class="response">${messages.processing}</div>`;
    
    const mobileNumber = document.getElementById('sendOTPMobileNumber').value;
    
    try {
        const response = await fetch(`${apiBaseUrl}/api/v1/auth/send-otp`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                mobile_number: mobileNumber
            })
        });
        
        const data = await response.json();
        
        if (response.ok && data.success) {
            // Auto-fill login with OTP form
            document.getElementById('loginWithOTPMobileNumber').value = mobileNumber;
            
            const message = getMessageFromResponse(data, messages.sendOTPForLoginSuccess);
            responseEl.innerHTML = `
                <div class="response success">
                    <h3>✅ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        } else {
            const message = getMessageFromResponse(data, messages.sendOTPForLoginFailed);
            responseEl.innerHTML = `
                <div class="response error">
                    <h3>❌ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        }
    } catch (error) {
        responseEl.innerHTML = `
            <div class="response error">
                <h3>❌ ${messages.error}</h3>
                <pre>${error.message}</pre>
            </div>
        `;
    }
}

// Handle Login with OTP
async function handleLoginWithOTP(e) {
    e.preventDefault();
    const responseEl = document.getElementById('loginWithOTPResponse');
    responseEl.innerHTML = `<div class="response">${messages.processing}</div>`;
    
    const mobileNumber = document.getElementById('loginWithOTPMobileNumber').value;
    const otpCode = document.getElementById('loginWithOTPCode').value;
    
    try {
        const response = await fetch(`${apiBaseUrl}/api/v1/auth/login-with-otp`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                mobile_number: mobileNumber,
                otp_code: otpCode
            })
        });
        
        const data = await response.json();
        
        if (response.ok && data.success) {
            // Store tokens
            if (data.object) {
                accessToken = data.object.access_token || '';
                refreshToken = data.object.refresh_token || '';
                localStorage.setItem('accessToken', accessToken);
                localStorage.setItem('refreshToken', refreshToken);
                updateTokenDisplay();
                
                // Auto-fill refresh token inputs
                document.getElementById('refreshToken').value = refreshToken;
                document.getElementById('logoutToken').value = refreshToken;
                document.getElementById('accessToken').value = accessToken;
                document.getElementById('profileAccessToken').value = accessToken;
                document.getElementById('changePasswordAccessToken').value = accessToken;
                document.getElementById('adminChangePasswordAccessToken').value = accessToken;
            }
            
            const message = getMessageFromResponse(data, messages.loginWithOTPSuccess);
            responseEl.innerHTML = `
                <div class="response success">
                    <h3>✅ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        } else {
            const message = getMessageFromResponse(data, messages.loginWithOTPFailed);
            responseEl.innerHTML = `
                <div class="response error">
                    <h3>❌ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        }
    } catch (error) {
        responseEl.innerHTML = `
            <div class="response error">
                <h3>❌ ${messages.error}</h3>
                <pre>${error.message}</pre>
            </div>
        `;
    }
}

// Handle Refresh Token
async function handleRefresh(e) {
    e.preventDefault();
    const responseEl = document.getElementById('refreshResponse');
    responseEl.innerHTML = `<div class="response">${messages.processing}</div>`;
    
    const token = document.getElementById('refreshToken').value || refreshToken;
    
    if (!token) {
        responseEl.innerHTML = `
            <div class="response error">
                <h3>❌ ${messages.error}</h3>
                <pre>${messages.refreshTokenRequired}</pre>
            </div>
        `;
        return;
    }
    
    try {
        const response = await fetch(`${apiBaseUrl}/api/v1/auth/refresh`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                refresh_token: token
            })
        });
        
        const data = await response.json();
        
        if (response.ok && data.success) {
            // Update tokens
            if (data.object) {
                accessToken = data.object.access_token || '';
                refreshToken = data.object.refresh_token || '';
                localStorage.setItem('accessToken', accessToken);
                localStorage.setItem('refreshToken', refreshToken);
                updateTokenDisplay();
                
                // Auto-fill inputs
                document.getElementById('refreshToken').value = refreshToken;
                document.getElementById('logoutToken').value = refreshToken;
                document.getElementById('accessToken').value = accessToken;
                document.getElementById('profileAccessToken').value = accessToken;
                document.getElementById('changePasswordAccessToken').value = accessToken;
                document.getElementById('adminChangePasswordAccessToken').value = accessToken;
            }
            
            const message = getMessageFromResponse(data, messages.refreshSuccess);
            responseEl.innerHTML = `
                <div class="response success">
                    <h3>✅ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        } else {
            const message = getMessageFromResponse(data, messages.refreshFailed);
            responseEl.innerHTML = `
                <div class="response error">
                    <h3>❌ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        }
    } catch (error) {
        responseEl.innerHTML = `
            <div class="response error">
                <h3>❌ ${messages.error}</h3>
                <pre>${error.message}</pre>
            </div>
        `;
    }
}

// Handle Get Profile
async function handleGetProfile(e) {
    e.preventDefault();
    const responseEl = document.getElementById('getProfileResponse');
    responseEl.innerHTML = `<div class="response">${messages.processing}</div>`;
    
    const accessTokenValue = document.getElementById('profileAccessToken').value || accessToken;
    
    if (!accessTokenValue) {
        responseEl.innerHTML = `
            <div class="response error">
                <h3>❌ ${messages.error}</h3>
                <pre>Access token is required</pre>
            </div>
        `;
        return;
    }
    
    try {
        const response = await fetch(`${apiBaseUrl}/api/v1/auth/me`, {
            method: 'GET',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${accessTokenValue}`
            }
        });
        
        const data = await response.json();
        
        if (response.ok && data.success) {
            const message = getMessageFromResponse(data, messages.getProfileSuccess);
            responseEl.innerHTML = `
                <div class="response success">
                    <h3>✅ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        } else {
            const message = getMessageFromResponse(data, messages.getProfileFailed);
            responseEl.innerHTML = `
                <div class="response error">
                    <h3>❌ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        }
    } catch (error) {
        responseEl.innerHTML = `
            <div class="response error">
                <h3>❌ ${messages.error}</h3>
                <pre>${error.message}</pre>
            </div>
        `;
    }
}

// Handle Change Password
async function handleChangePassword(e) {
    e.preventDefault();
    const responseEl = document.getElementById('changePasswordResponse');
    responseEl.innerHTML = `<div class="response">${messages.processing}</div>`;
    
    const currentPassword = document.getElementById('currentPassword').value;
    const newPassword = document.getElementById('newPassword').value;
    const accessTokenValue = document.getElementById('changePasswordAccessToken').value || accessToken;
    
    if (!accessTokenValue) {
        responseEl.innerHTML = `
            <div class="response error">
                <h3>❌ ${messages.error}</h3>
                <pre>Access token is required</pre>
            </div>
        `;
        return;
    }
    
    try {
        const response = await fetch(`${apiBaseUrl}/api/v1/auth/change-password`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${accessTokenValue}`
            },
            body: JSON.stringify({
                current_password: currentPassword,
                new_password: newPassword
            })
        });
        
        const data = await response.json();
        
        if (response.ok && data.success) {
            // Clear password fields
            document.getElementById('currentPassword').value = '';
            document.getElementById('newPassword').value = '';
            
            const message = getMessageFromResponse(data, messages.changePasswordSuccess);
            responseEl.innerHTML = `
                <div class="response success">
                    <h3>✅ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        } else {
            const message = getMessageFromResponse(data, messages.changePasswordFailed);
            responseEl.innerHTML = `
                <div class="response error">
                    <h3>❌ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        }
    } catch (error) {
        responseEl.innerHTML = `
            <div class="response error">
                <h3>❌ ${messages.error}</h3>
                <pre>${error.message}</pre>
            </div>
        `;
    }
}

// Handle Admin Change Password
async function handleAdminChangePassword(e) {
    e.preventDefault();
    const responseEl = document.getElementById('adminChangePasswordResponse');
    responseEl.innerHTML = `<div class="response">${messages.processing}</div>`;
    
    const userID = document.getElementById('adminChangePasswordUserID').value;
    const newPassword = document.getElementById('adminNewPassword').value;
    const accessTokenValue = document.getElementById('adminChangePasswordAccessToken').value || accessToken;
    
    if (!accessTokenValue) {
        responseEl.innerHTML = `
            <div class="response error">
                <h3>❌ ${messages.error}</h3>
                <pre>Access token is required</pre>
            </div>
        `;
        return;
    }
    
    if (!userID) {
        responseEl.innerHTML = `
            <div class="response error">
                <h3>❌ ${messages.error}</h3>
                <pre>User ID is required</pre>
            </div>
        `;
        return;
    }
    
    try {
        const response = await fetch(`${apiBaseUrl}/api/v1/auth/admin/change-password`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${accessTokenValue}`
            },
            body: JSON.stringify({
                user_id: userID,
                new_password: newPassword
            })
        });
        
        const data = await response.json();
        
        if (response.ok && data.success) {
            // Clear password field
            document.getElementById('adminNewPassword').value = '';
            
            const message = getMessageFromResponse(data, messages.adminChangePasswordSuccess);
            responseEl.innerHTML = `
                <div class="response success">
                    <h3>✅ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        } else {
            const message = getMessageFromResponse(data, messages.adminChangePasswordFailed);
            responseEl.innerHTML = `
                <div class="response error">
                    <h3>❌ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        }
    } catch (error) {
        responseEl.innerHTML = `
            <div class="response error">
                <h3>❌ ${messages.error}</h3>
                <pre>${error.message}</pre>
            </div>
        `;
    }
}

// Handle Logout
async function handleLogout(e) {
    e.preventDefault();
    const responseEl = document.getElementById('logoutResponse');
    responseEl.innerHTML = `<div class="response">${messages.processing}</div>`;
    
    const refreshTokenValue = document.getElementById('logoutToken').value || refreshToken;
    const accessTokenValue = document.getElementById('accessToken').value || accessToken;
    
    if (!refreshTokenValue || !accessTokenValue) {
        responseEl.innerHTML = `
            <div class="response error">
                <h3>❌ ${messages.error}</h3>
                <pre>${messages.tokensRequired}</pre>
            </div>
        `;
        return;
    }
    
    try {
        const response = await fetch(`${apiBaseUrl}/api/v1/auth/logout`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': `Bearer ${accessTokenValue}`
            },
            body: JSON.stringify({
                refresh_token: refreshTokenValue
            })
        });
        
        const data = await response.json();
        
        if (response.ok && data.success) {
            // Clear tokens
            clearTokens();
            
            const message = getMessageFromResponse(data, messages.logoutSuccess);
            responseEl.innerHTML = `
                <div class="response success">
                    <h3>✅ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        } else {
            const message = getMessageFromResponse(data, messages.logoutFailed);
            responseEl.innerHTML = `
                <div class="response error">
                    <h3>❌ ${message}</h3>
                    <pre>${JSON.stringify(data, null, 2)}</pre>
                </div>
            `;
        }
    } catch (error) {
        responseEl.innerHTML = `
            <div class="response error">
                <h3>❌ ${messages.error}</h3>
                <pre>${error.message}</pre>
            </div>
        `;
    }
}

// Update token display
function updateTokenDisplay() {
    document.getElementById('currentAccessToken').textContent = accessToken || messages.notSet;
    document.getElementById('currentRefreshToken').textContent = refreshToken || messages.notSet;
}

// Clear tokens
function clearTokens() {
    accessToken = '';
    refreshToken = '';
    localStorage.removeItem('accessToken');
    localStorage.removeItem('refreshToken');
    updateTokenDisplay();
    document.getElementById('refreshToken').value = '';
    document.getElementById('logoutToken').value = '';
    document.getElementById('accessToken').value = '';
    document.getElementById('profileAccessToken').value = '';
    document.getElementById('changePasswordAccessToken').value = '';
    document.getElementById('adminChangePasswordAccessToken').value = '';
}


