# Safeboard

Сервис обмена информацией об угрозах информационной безопасности, предоставляющий RESTful API на базе спецификации OpenAPI 3.0. Реализован на языке Go с использованием СУБД PostgreSQL.

---

## 1. Назначение и функциональные характеристики

Сервис предназначен для централизованной регистрации, модификации и выборки метаданных о вредоносных объектах по их криптографическим идентификаторам (MD5).

### Соответствие спецификации OpenAPI 3.0
Архитектура сетевых интерфейсов строго следует контракту OpenAPI 3.0:
- `POST /info` (`operationId: createThreat`) — создание новой записи об угрозе с контролем уникальности первичного ключа (`md5`);
- `GET /info/{md5}` (`operationId: getInfoByMd5`) — получение полной информации об объекте по его хеш-сумме;
- `PUT /info/{md5}` (`operationId: updateThreat`) — полная замена атрибутов существующего объекта с автоматическим обновлением временной метки модификации.

### Реализованные функциональные расширения
1. **Расширенная доменная модель**: модель угрозы дополнена атрибутами `sha256`, `threat_type`, `severity`, `file_type`, `description`, `tags`, `detected_at`, `created_at`, `updated_at`.
2. **Двухуровневая валидация и нормализация данных**:
   - На уровне транспортного слоя: валидация формата и обязательности полей при десериализации JSON через теги структуры (`validator/v10`).
   - На уровне доменной модели: верификация инвариантов бизнес-логики, проверка длины и синтаксиса шестнадцатеричных строк, нормализация регистра символов (приведение хеш-сумм и тегов к нижнему регистру).
   - На уровне СУБД: ограничения целостности (`CHECK constraints`) на допустимые значения перечислений и форматы строк.
3. **Реляционное хранилище**:
   - Пул соединений к PostgreSQL 18 на базе драйвера `pgxpool`.
   - Быстрый доступ по первичному ключу (`md5`).
4. **Контейнеризация и управление схемой**:
   - Описание инфраструктуры в `docker-compose.yaml`.
   - Версионированные SQL-миграции схемы данных с использованием инструмента `golang-migrate`.
5. **Отказоустойчивость и безопасность**:
   - Graceful Shutdown с перехватом системных сигналов `SIGINT` и `SIGTERM`.
   - Контроль таймаутов на сетевом уровне и на уровне операций с базой.
   - Сквозной контекстный идентификатор запроса (`X-Request-ID`).
   - Структурированное логирование с раздельными потоками вывода в консоль и локальные файлы.
   - Защита от аварийных завершений горутин.
   - Предотвращение SQL-инъекций за счёт параметризованных запросов.
   - Маскирование внутренних системных ошибок в ответах клиенту с кодом `500 Internal Server Error`.

---

## 2. Архитектура программного комплекса

```text
safeboard/
├── cmd/
│   └── safeboard/
│       └── main.go                  # Точка входа
├── internal/
│   ├── core/                        # Общесистемные компоненты
│   │   ├── domain/                  # Сущность Threat, валидация инвариантов, нормализация
│   │   ├── errors/                  # Доменные ошибки (ErrNotFound, ErrInvalidArgument, ErrConflict)
│   │   ├── logger/                  # Инициализация и конфигурация Zap-логгера
│   │   ├── repository/postgres/pool # Пул соединений pgxpool с поддержкой таймаутов
│   │   └── transport/http/          # HTTP-сервер, middleware, десериализация и сериализация
│   └── features/
│       └── threats/                 # Модуль предметной области (Threats)
│           ├── repository/postgres/ # Адаптер доступа к данным (PostgreSQL)
│           ├── service/             # Сервисный слой бизнес-логики
│           └── transport/http/      # Транспортный уровень: обработчики HTTP-запросов и DTO
├── migrations/                      # Файлы миграций схемы реляционной БД
├── docker-compose.yaml              # Конфигурация вспомогательных сервисов окружения
└── Makefile                         # Сценарии сборки, миграции и запуска
```

---

## 3. Спецификация модели данных

### Схема сущности `Threat`

| Атрибут | Тип Go | Тип PostgreSQL | Обязательность | Ограничения и правила валидации |
| :--- | :--- | :--- | :--- | :--- |
| `md5` | `string` | `VARCHAR(32)` | Да (PK) | 32 шестнадцатеричных символа, регистронезависимый ввод, хранение в нижнем регистре |
| `name` | `string` | `VARCHAR(255)` | Да | Длина от 1 до 255 непробельных символов |
| `sha256` | `*string` | `VARCHAR(64)` | Нет | 64 шестнадцатеричных символа, хранение в нижнем регистре |
| `threat_type` | `string` | `VARCHAR(50)` | Да | Допустимые значения: `malware`, `ransomware`, `trojan`, `backdoor`, `spyware`, `miner`, `adware`, `worm`, `virus`, `other` |
| `severity` | `string` | `VARCHAR(20)` | Да | Допустимые значения: `low`, `medium`, `high`, `critical` |
| `file_type` | `*string` | `VARCHAR(50)` | Нет | Длина до 50 символов |
| `description`| `*string` | `TEXT` | Нет | Длина до 5000 символов |
| `tags` | `[]string` | `TEXT[]` | Нет | Массив строк длиной до 50 символов каждая |
| `detected_at`| `*time.Time` | `TIMESTAMPTZ` | Нет | Временная метка в формате UTC |
| `created_at` | `time.Time` | `TIMESTAMPTZ` | Да | Инициализируется сервером СУБД по умолчанию (`NOW()`) |
| `updated_at` | `time.Time` | `TIMESTAMPTZ` | Да | Обновляется значением текущего времени при операции `PUT` |

---

## 4. Требования к окружению и развёртывание

### Системные требования
- Среда выполнения Go версии 1.22 или выше;
- Утилиты Docker и Docker Compose;
- Интерпретатор команд GNU Make.

### Процедура запуска

1. **Запуск контейнера СУБД:**
   ```bash
   make env-up
   ```

2. **Активация сетевого моста для локального порта СУБД:**
   ```bash
   make env-port-forward
   ```

3. **Применение схемы миграций:**
   ```bash
   make migrate-up
   ```

4. **Запуск сервиса:**
   ```bash
   make safeboard-run
   ```

По умолчанию сетевой интерфейс сервиса принимает входящие TCP-соединения на порту `5050` (`http://localhost:5050`).

---

## 5. Протокол взаимодействия и примеры вызовов

### 5.1. Регистрация новой угрозы: `POST /info`

Создаёт новую запись об объекте. При наличии записи с идентичным значением `md5` возвращается ошибка конфликта.

**Пример запроса:**
```bash
curl -i -X POST http://localhost:5050/info \
  -H "Content-Type: application/json" \
  -d '{
    "md5": "d41d8cd98f00b204e9800998ecf8427e",
    "name": "Trojan-Ransom.Win32.WannaCry",
    "sha256": "ed01ebf8333400e4374273522311400cb9e229713fa8ff4146a5e2c5999f00fb",
    "threat_type": "ransomware",
    "severity": "critical",
    "file_type": "exe",
    "description": "WannaCry ransomware cryptoworm targeting Microsoft Windows OS",
    "tags": ["ransomware", "wannacry", "cryptor", "apt"]
  }'
```

**Ответ `201 Created`:**
```json
{
  "md5": "d41d8cd98f00b204e9800998ecf8427e",
  "name": "Trojan-Ransom.Win32.WannaCry",
  "sha256": "ed01ebf8333400e4374273522311400cb9e229713fa8ff4146a5e2c5999f00fb",
  "threat_type": "ransomware",
  "severity": "critical",
  "file_type": "exe",
  "description": "WannaCry ransomware cryptoworm targeting Microsoft Windows OS",
  "tags": ["ransomware", "wannacry", "cryptor", "apt"],
  "detected_at": null,
  "created_at": "2026-11-05T22:01:32.460013+03:00",
  "updated_at": "2026-11-05T22:01:32.460013+03:00"
}
```

**Ответ `409 Conflict` (при нарушении уникальности первичного ключа):**
```json
{
  "message": "failed to create threat",
  "details": "create threat: threat with md5 d41d8cd98f00b204e9800998ecf8427e already exists: conflict"
}
```

---

### 5.2. Получение сведений об объекте: `GET /info/{md5}`

Возвращает полный набор атрибутов зарегистрированной угрозы по её значению `md5`.

**Пример запроса:**
```bash
curl -i -X GET http://localhost:5050/info/d41d8cd98f00b204e9800998ecf8427e
```

**Ответ `200 OK`:**
```json
{
  "md5": "d41d8cd98f00b204e9800998ecf8427e",
  "name": "Trojan-Ransom.Win32.WannaCry",
  "sha256": "ed01ebf8333400e4374273522311400cb9e229713fa8ff4146a5e2c5999f00fb",
  "threat_type": "ransomware",
  "severity": "critical",
  "file_type": "exe",
  "description": "WannaCry ransomware cryptoworm targeting Microsoft Windows OS",
  "tags": ["ransomware", "wannacry", "cryptor", "apt"],
  "detected_at": null,
  "created_at": "2026-11-05T22:01:32.460013+03:00",
  "updated_at": "2026-11-05T22:01:32.460013+03:00"
}
```

**Ответ `404 Not Found` (объект отсутствует в хранилище):**
```json
{
  "message": "failed to get threat",
  "details": "get threat: threat with md5 d41d8cd98f00b204e9800998ecf8427e not found: not found"
}
```

**Ответ `400 Bad Request` (некорректный синтаксис MD5):**
```json
{
  "message": "failed to get threat",
  "details": "validate md5: invalid md5 short-hash: invalid argument"
}
```

---

### 5.3. Модификация атрибутов угрозы: `PUT /info/{md5}`

Выполняет полную замену изменяемых полей существующего объекта.

**Пример запроса:**
```bash
curl -i -X PUT http://localhost:5050/info/d41d8cd98f00b204e9800998ecf8427e \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Trojan-Ransom.Win32.WannaCry.v2",
    "sha256": "ed01ebf8333400e4374273522311400cb9e229713fa8ff4146a5e2c5999f00fb",
    "threat_type": "ransomware",
    "severity": "critical",
    "file_type": "exe",
    "description": "Updated killswitch domain analysis",
    "tags": ["ransomware", "patched", "wannacry"]
  }'
```

**Ответ `200 OK` (значение `updated_at` актуализировано):**
```json
{
  "md5": "d41d8cd98f00b204e9800998ecf8427e",
  "name": "Trojan-Ransom.Win32.WannaCry.v2",
  "sha256": "ed01ebf8333400e4374273522311400cb9e229713fa8ff4146a5e2c5999f00fb",
  "threat_type": "ransomware",
  "severity": "critical",
  "file_type": "exe",
  "description": "Updated killswitch domain analysis",
  "tags": ["ransomware", "patched", "wannacry"],
  "detected_at": null,
  "created_at": "2026-11-05T22:01:32.460013+03:00",
  "updated_at": "2026-11-05T22:01:39.813916+03:00"
}
```

---

## 6. Конфигурация параметров среды (.env)

| Переменная | Значение по умолчанию | Описание назначения |
| :--- | :--- | :--- |
| `HTTP_ADDR` | `:5050` | Сетевой интерфейс и TCP-порт для прослушивания входящих соединений |
| `HTTP_SHUTDOWN_TIMEOUT` | `30s` | Лимит времени на завершение обработки текущих запросов при останове |
| `POSTGRES_HOST` | `127.0.0.1` | Сетевой адрес хоста СУБД PostgreSQL |
| `POSTGRES_PORT` | `5432` | Сетевой порт СУБД PostgreSQL |
| `POSTGRES_USER` | `safeboard-user` | Идентификатор пользователя базы данных |
| `POSTGRES_PASSWORD` | `safeboard-password` | Аутентификационные данные пользователя |
| `POSTGRES_DB` | `safeboard-db` | Наименование целевой базы данных |
| `POSTGRES_TIMEOUT` | `5s` | Предельное время выполнения единичной операции с базой данных |
| `LOGGER_LEVEL` | `DEBUG` | Пороговый уровень фиксации событий (`DEBUG`, `INFO`, `WARN`, `ERROR`) |
| `LOGGER_FOLDER` | `out/logs` | Путь к директории сохранения файлов структурированных журналов |

---

## 7. Справочник команд Makefile

В проекте настроен `Makefile` для управления жизненным циклом инфраструктуры, миграциями и запуском сервиса.

| Команда | Обязательные аргументы | Описание |
| :--- | :--- | :--- |
| `make env-up` | — | Запуск контейнера СУБД PostgreSQL (`safeboard-postgres`) в фоновом режиме |
| `make env-down` | — | Остановка и удаление контейнеров PostgreSQL и сервиса проброса портов |
| `make env-cleanup` | — | Остановка окружения и интерактивное удаление локальных файлов тома СУБД (`out/pgdata`) |
| `make env-port-forward` | — | Запуск контейнера `socat` для проброса порта PostgreSQL (`127.0.0.1:5432`) на хост |
| `make env-port-close` | — | Остановка контейнера перенаправления порта (`port-forwarder`) |
| `make migrate-create` | `seq=<name>` | Генерация новой пары шаблонных файлов миграций (`.up.sql` и `.down.sql`). Пример: `make migrate-create seq=threats_index` |
| `make migrate-up` | — | Применение всех накопленных миграций схемы данных |
| `make migrate-down` | — | Откат последней применённой миграции схемы |
| `make migrate-action` | `action=<action>` | Выполнение произвольной команды утилиты `golang-migrate` (например: `make migrate-action action=version` или `make migrate-action action="force 1"`) |
| `make safeboard-run` | — | Компиляция и запуск исполняемого модуля приложения (`go run cmd/safeboard/main.go`) с экспортом переменных из `.env` |
