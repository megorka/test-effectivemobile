## Как запустить
1. Склонировать репозиторий
```bash
git clone https://github.com/megorka/test-effectivemobile.git
```
2. Перейти в директорию
```bash
cd test-effectivemobile
```
3. Убедись, что у тебя установлены [Docker](https://www.docker.com/) и [Docker Compose](https://docs.docker.com/compose/)
4. Запустить Docker Compose
```bash
docker compose up -d
```
И сервис будет доступен по адресу http://localhost

## Проверка работоспособности
Открой терминал и выполни:
```bash
curl http://localhost
```
Если все хорошо, то должно быть:
```
Hello from Effective Mobile!
```

## Как это работает
Nginx выступает обратным прокси и перенаправляет запросы
Все запросы перенаправляются на бэкенд-сервис который возвращает Hello from Effective Mobile!
Сами контейнеры работает во внутренней сети, выставлен только 1 порт - 80
