# Kanban CLI

Простой интерактивный менеджер задач в терминале, написанный на Go.

## Запуск

```bash
go run main.go
```

Справка:

```bash
go run main.go --help
```

## Меню

1. Создать таску — добавляет задачу со статусом `TODO`.
2. Пометить выполненным — меняет статус задачи на `DONE`.
3. Удалить таску — удаляет задачу по ID.
4. Все таски — выводит таблицу задач.
5. Завершить работу программы — закрывает программу.

## Данные

Задачи сохраняются в файле `tasks.txt`. Формат одной строки:

```text
id;status;title
```

Пример:

```text
1;DONE;Write tests
2;TODO;Fix bug
```

## Пример

```text
+----+----------------------+-------------+
| ID | Title                | Status      |
+----+----------------------+-------------+
|  1 | Write tests          | TODO        |
+----+----------------------+-------------+
```

## Команда

- Sabira Sarybayyou — [@sabirakina-won](https://github.com/sabirakina-won)
- Malika Kossymbayeva — @mkossy
- Sabira Sarybayyou — @sasar
