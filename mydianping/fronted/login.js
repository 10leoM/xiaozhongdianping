const API_BASE = "/api/v1";
const TOKEN_KEY = "dianping_token";
const form = document.getElementById("login-form");
const phoneInput = document.getElementById("phone");
const passwordField = document.getElementById("password-field");
const passwordInput = document.getElementById("password");
const codeField = document.getElementById("code-field");
const codeInput = document.getElementById("code");
const sendCodeBtn = document.getElementById("send-code");
const message = document.getElementById("message");
const tabs = document.querySelectorAll(".tab");

let mode = "password";
let countdownTimer = null;
let secondsLeft = 0;

function switchMode(nextMode) {
    mode = nextMode;
    tabs.forEach(tab => tab.classList.toggle("active", tab.dataset.mode === mode));
    if (mode === "password") {
        passwordField.classList.remove("hidden");
        codeField.classList.add("hidden");
        passwordInput.required = true;
        codeInput.required = false;
    } else {
        passwordField.classList.add("hidden");
        codeField.classList.remove("hidden");
        passwordInput.required = false;
        codeInput.required = true;
    }
    message.textContent = "";
}

function showMessage(text, isError = false) {
    message.textContent = text;
    message.style.color = isError ? "#ff4d4f" : "#059669";
}

function getStoredToken() {
    return window.localStorage.getItem(TOKEN_KEY);
}

function saveToken(token) {
    if (!token) return;
    window.localStorage.setItem(TOKEN_KEY, token);
}

async function request(url, payload) {
    const token = getStoredToken();
    const resp = await fetch(url, {
        method: "POST",
        headers: {
            "Content-Type": "application/json",
            ...(token ? { Authorization: `Bearer ${token}` } : {}),
        },
        body: JSON.stringify(payload),
    });
    const data = await resp.json();
    if (!resp.ok || data.code !== 100001) {
        throw new Error(data.message || "请求失败");
    }
    return data;
}

function startCountdown() {
    secondsLeft = 60;
    sendCodeBtn.disabled = true;
    sendCodeBtn.textContent = `${secondsLeft}s 后可重发`;
    countdownTimer = setInterval(() => {
        secondsLeft -= 1;
        if (secondsLeft <= 0) {
            clearInterval(countdownTimer);
            sendCodeBtn.disabled = false;
            sendCodeBtn.textContent = "发送验证码";
            return;
        }
        sendCodeBtn.textContent = `${secondsLeft}s 后可重发`;
    }, 1000);
}

sendCodeBtn.addEventListener("click", async () => {
    const phone = phoneInput.value.trim();
    if (!/^1[0-9]{10}$/.test(phone)) {
        showMessage("请输入有效的手机号", true);
        return;
    }
    try {
        const result = await request(`${API_BASE}/send-code`, { phone });
        const code = result?.data?.code;
        const hint = code ? `验证码：${code}` : "验证码已发送，请查收短信";
        showMessage(hint);
        if (code) {
            alert(`用于测试环境的验证码：${code}`);
        }
        startCountdown();
    } catch (err) {
        showMessage(err.message, true);
    }
});

form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const phone = phoneInput.value.trim();
    const payload = { phone };

    if (!/^1[0-9]{10}$/.test(phone)) {
        showMessage("请输入有效的手机号", true);
        return;
    }

    if (mode === "password") {
        payload.password = passwordInput.value;
        if (!payload.password) {
            showMessage("请输入密码", true);
            return;
        }
    } else {
        payload.code = codeInput.value;
        if (!payload.code) {
            showMessage("请输入验证码", true);
            return;
        }
    }

    try {
        const data = await request(`${API_BASE}/login`, payload);
        const { user, token } = data.data;
        saveToken(token);
        showMessage(`欢迎回来，${user.nick_name || user.phone}`);
        form.reset();
        if (countdownTimer) {
            clearInterval(countdownTimer);
            sendCodeBtn.disabled = false;
            sendCodeBtn.textContent = "发送验证码";
        }
    } catch (err) {
        showMessage(err.message, true);
    }
});

tabs.forEach(tab => tab.addEventListener("click", () => switchMode(tab.dataset.mode)));
