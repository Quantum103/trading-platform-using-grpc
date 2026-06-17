        const API_GATEWAY_URL = 'http://localhost:8080/api/register';

        const form = document.getElementById('registerForm');
        const submitBtn = document.getElementById('submitBtn');
        const globalMessage = document.getElementById('globalMessage');

        // Вспомогательная функция для показа ошибок
        const showError = (input, show) => {
            const formGroup = input.closest('.form-group');
            if (show) {
                formGroup.classList.add('error');
            } else {
                formGroup.classList.remove('error');
            }
        };

        // Валидация Email
        const isValidEmail = (email) => {
            return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email);
        };

        // Обработка отправки формы
        form.addEventListener('submit', async (e) => {
            e.preventDefault();
            globalMessage.className = 'global-message'; // Сброс сообщений
            globalMessage.style.display = 'none';

            // Получаем значения
            const username = document.getElementById('username');
            const email = document.getElementById('email');
            const password = document.getElementById('password');
            const confirmPassword = document.getElementById('confirmPassword');

            let isValid = true;

            // Валидация
            if (username.value.trim().length < 3) {
                showError(username, true);
                isValid = false;
            } else {
                showError(username, false);
            }

            if (!isValidEmail(email.value)) {
                showError(email, true);
                isValid = false;
            } else {
                showError(email, false);
            }

            if (password.value.length < 8) {
                showError(password, true);
                isValid = false;
            } else {
                showError(password, false);
            }

            if (password.value !== confirmPassword.value || confirmPassword.value === '') {
                showError(confirmPassword, true);
                isValid = false;
            } else {
                showError(confirmPassword, false);
            }

            if (!isValid) return;

            // Подготовка данных для отправки на Go Gateway
            const payload = {
                username: username.value.trim(),
                email: email.value.trim(),
                password: password.value
            };

            // UI: Состояние загрузки
            submitBtn.classList.add('loading');
            submitBtn.disabled = true;

            try {
                const response = await fetch(API_GATEWAY_URL, {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json',
                        'Accept': 'application/json'
                    },
                    body: JSON.stringify(payload)
                });

                const data = await response.json();

                if (response.ok) {
                    // Успех
                    globalMessage.textContent = data.message || 'Регистрация прошла успешно! Перенаправление...';
                    globalMessage.classList.add('success');
                    form.reset();
                    
                    // Опционально: редирект на страницу логина или дашборд
                    // setTimeout(() => window.location.href = '/login', 2000);
                } else {
                    // Ошибка от сервера (например, 400 Bad Request или 409 Conflict)
                    throw new Error(data.error || data.message || 'Ошибка при регистрации');
                }
            } catch (error) {
                // Сетевая ошибка или ошибка от сервера
                globalMessage.textContent = error.message || 'Не удалось подключиться к серверу. Проверьте CORS.';
                globalMessage.classList.add('error');
            } finally {
                // UI: Возврат в исходное состояние
                submitBtn.classList.remove('loading');
                submitBtn.disabled = false;
            }
        });

        // Убираем ошибки при вводе
        document.querySelectorAll('input').forEach(input => {
            input.addEventListener('input', () => showError(input, false));
        });