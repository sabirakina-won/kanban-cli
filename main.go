package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Task struct {
	ID     int
	Title  string
	Status string
}

const fileName = "tasks.txt"

func main() {
	if len(os.Args) > 1 {
		if os.Args[1] == "--help" || os.Args[1] == "-h" {
			printHelp()
		} else {
			fmt.Println("Неизвестный аргумент. Используйте --help для справки.")
		}
		return
	}

	tasks := loadTasks()
	reader := bufio.NewReader(os.Stdin)

	for {
		printMenu()
		choice := readLine(reader)

		switch choice {
		case "1":
			createTask(&tasks, reader)
		case "2":
			markDone(&tasks, reader)
		case "3":
			deleteTask(&tasks, reader)
		case "4":
			printTasks(tasks)
		case "5":
			fmt.Println("Работа программы завершена.")
			return
		default:
			fmt.Println("Неверный ввод. Введите число от 1 до 5.")
		}
	}
}

func printMenu() {
	fmt.Println("\n=== МЕНЮ ЗАДАЧ ===")
	fmt.Println("1. Создать таску")
	fmt.Println("2. Пометить выполненным")
	fmt.Println("3. Удалить таску")
	fmt.Println("4. Все таски")
	fmt.Println("5. Завершить работу программы")
	fmt.Print("Выберите действие (1-5): ")
}

func printHelp() {
	fmt.Println(`Kanban CLI — консольный менеджер задач в интерактивном режиме.

Использование:
  go run main.go         Запуск интерактивного меню
  go run main.go --help  Показать эту справку

Доступные команды в меню:
  1. Создать таску          — добавляет новую задачу (TODO)
  2. Пометить выполненным   — переводит задачу по ID в статус DONE
  3. Удалить таску          — удаляет задачу по ID
  4. Все таски              — показывает доску задач
  5. Завершить работу       — закрывает программу`)
}

func readLine(reader *bufio.Reader) string {
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func createTask(tasks *[]Task, reader *bufio.Reader) {
	fmt.Print("Введите название таски: ")
	title := readLine(reader)

	if title == "" {
		fmt.Println("Error: название не может быть пустым.")
		return
	}
	if strings.Contains(title, ";") {
		fmt.Println("Error: название не может содержать символ ;")
		return
	}

	*tasks = append(*tasks, Task{
		ID:     nextID(*tasks),
		Title:  title,
		Status: "TODO",
	})
	saveTasks(*tasks)
	fmt.Println("Задача создана.")
}

func markDone(tasks *[]Task, reader *bufio.Reader) {
	id, ok := readID(reader)
	if !ok {
		return
	}

	for i := range *tasks {
		if (*tasks)[i].ID == id {
			if (*tasks)[i].Status == "DONE" {
				fmt.Printf("Error: задача %d уже выполнена.\n", id)
				return
			}
			(*tasks)[i].Status = "DONE"
			saveTasks(*tasks)
			fmt.Println("Задача отмечена как выполненная.")
			return
		}
	}

	fmt.Printf("Error: задача с ID %d не найдена.\n", id)
}

func deleteTask(tasks *[]Task, reader *bufio.Reader) {
	id, ok := readID(reader)
	if !ok {
		return
	}

	for i, task := range *tasks {
		if task.ID == id {
			*tasks = append((*tasks)[:i], (*tasks)[i+1:]...)
			saveTasks(*tasks)
			fmt.Println("Задача удалена.")
			return
		}
	}

	fmt.Printf("Error: задача с ID %d не найдена.\n", id)
}

func readID(reader *bufio.Reader) (int, bool) {
	fmt.Print("Введите ID задачи: ")
	id, err := strconv.Atoi(readLine(reader))
	if err != nil || id < 1 {
		fmt.Println("Error: ID должен быть числом.")
		return 0, false
	}
	return id, true
}

func nextID(tasks []Task) int {
	max := 0
	for _, task := range tasks {
		if task.ID > max {
			max = task.ID
		}
	}
	return max + 1
}

func printTasks(tasks []Task) {
	if len(tasks) == 0 {
		fmt.Println("Список задач пуст.")
		return
	}

	fmt.Println("+----+----------------------+-------------+")
	fmt.Println("| ID | Title                | Status      |")
	fmt.Println("+----+----------------------+-------------+")
	for _, task := range tasks {
		fmt.Printf("| %2d | %-20s | %-11s |\n", task.ID, shortTitle(task.Title), task.Status)
	}
	fmt.Println("+----+----------------------+-------------+")
}

func shortTitle(title string) string {
	runes := []rune(title)
	if len(runes) > 20 {
		return string(runes[:17]) + "..."
	}
	return title
}

func loadTasks() []Task {
	file, err := os.Open(fileName)
	if err != nil {
		return []Task{}
	}
	defer file.Close()

	var tasks []Task
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		parts := strings.SplitN(scanner.Text(), ";", 3)
		if len(parts) != 3 {
			continue
		}
		id, err := strconv.Atoi(parts[0])
		if err != nil || id < 1 || (parts[1] != "TODO" && parts[1] != "DONE") {
			continue
		}
		tasks = append(tasks, Task{ID: id, Status: parts[1], Title: parts[2]})
	}
	return tasks
}

func saveTasks(tasks []Task) {
	file, err := os.Create(fileName)
	if err != nil {
		fmt.Println("Error: не удалось сохранить задачи.")
		return
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	for _, task := range tasks {
		fmt.Fprintf(writer, "%d;%s;%s\n", task.ID, task.Status, task.Title)
	}
	writer.Flush()
}
