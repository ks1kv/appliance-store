# Магазин бытовой техники

## Технологии

- **Backend:** Go 1.21+ (Gin framework)
- **Database:** PostgreSQL 15+
- **Frontend:** JavaScript (Vanilla JS)

## Структура БД

- `manufacturers` - производители
- `product_names` - названия товаров с категориями
- `products` - товары (название, производитель, гарантия в месяцах, цена)

## Функционал

- Просмотр каталога товаров
- Поиск по названию товара
- Фильтр по производителю
- Фильтр по ценовому диапазону

## Установка

### 1. Требования

```bash
# Установите PostgreSQL
https://www.postgresql.org/download/

# Установите Go
https://go.dev/download/
```

### 2. Настройка PostgreSQL

Откройте SQL Shell (psql):

```sql
-- Создайте базу с UTF-8 кодировкой
CREATE DATABASE appliance_store
    WITH 
    ENCODING = 'UTF8'
    LC_COLLATE = 'Russian_Russia.1251'
    LC_CTYPE = 'Russian_Russia.1251'
    TEMPLATE = template0;

-- Создайте пользователя
CREATE USER myuser WITH PASSWORD 'mypassword';

-- Выдайте права
GRANT ALL PRIVILEGES ON DATABASE appliance_store TO myuser;

-- Подключитесь к базе
\c appliance_store

-- Выдайте права на схему
GRANT ALL ON SCHEMA public TO myuser;
```

### 3. Клонирование и установка зависимостей

```bash
git clone https://github.com/your-username/appliance-store.git
cd appliance-store

# Установите зависимости Go
go mod download
```

### 4. Загрузка данных в БД

В SQL Shell (psql) подключитесь к базе:

```sql
-- Подключение
Server [localhost]: (Enter)
Database [postgres]: appliance_store
Port [5432]: (Enter)
Username [postgres]: myuser
Password: mypassword

-- Установите кодировку и загрузите данные
\encoding UTF8
\i 'полный_путь_к_проекту/database/schema.sql'
\i 'полный_путь_к_проекту/database/demo_data.sql'

-- Проверка (должно вернуть 18)
SELECT COUNT(*) FROM products;
```

**Пример для Windows:**
```sql
\i 'C:/appliance-store/database/schema.sql'
\i 'C:/appliance-store/database/demo_data.sql'
```

### 5. Настройка подключения (опционально)

Если используете другие параметры подключения, измените в `main.go`:

```go
const (
    host     = "localhost"
    port     = 5432
    user     = "myuser"
    password = "mypassword"
    dbname   = "appliance_store"
)
```

### 6. Запуск

```bash
go run main.go
```

Приложение доступно по адресу: http://localhost:8080

## API

```
GET  /                  - главная страница
GET  /api/products      - все товары (JSON)
GET  /api/search        - поиск товаров
GET  /api/manufacturers - список производителей
GET  /api/product-names - список названий товаров
```

### Параметры поиска

```
GET /api/search?product_name=холодильник&manufacturer=Samsung&min_price=10000&max_price=100000
```

## Решение проблем

### Ошибка кодировки (кракозябры)

Пересоздайте базу с UTF-8:

```sql
DROP DATABASE appliance_store;
CREATE DATABASE appliance_store WITH ENCODING = 'UTF8';
```

### Ошибка 500 при запросах к API

Проверьте что данные загружены:

```sql
SELECT COUNT(*) FROM products;
```

Должно вернуть 18.

### psql команда не найдена (Windows)

Используйте полный путь:

```powershell
& "C:\Program Files\PostgreSQL\16\bin\psql.exe" -U myuser -d appliance_store
```