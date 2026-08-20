package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Task struct {
	id     int
	title  string
	status string
}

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

		if choice == "1" {
			createTask(&tasks, reader)
		} else if choice == "2" {
			finishTask(&tasks, reader)
		} else if choice == "3" {
			removeTask(&tasks, reader)
		} else if choice == "4" {
			printTasks(tasks)
		} else if choice == "5" {
			fmt.Println("Работа программы завершена.")
			return
		} else {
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
	fmt.Println("Kanban CLI — консольный менеджер задач в интерактивном режиме.")
	fmt.Println()
	fmt.Println("Использование:")
	fmt.Println("  go run main.go         Запуск интерактивного меню")
	fmt.Println("  go run main.go --help  Показать эту справку")
	fmt.Println()
	fmt.Println("Доступные команды в меню:")
	fmt.Println("  1. Создать таску          — добавляет новую задачу (TODO)")
	fmt.Println("  2. Пометить выполненным   — переводит задачу по ID в статус DONE")
	fmt.Println("  3. Удалить таску          — удаляет задачу по ID")
	fmt.Println("  4. Все таски              — показывает доску задач")
	fmt.Println("  5. Завершить работу       — закрывает программу")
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

	newTask := Task{}
	newTask.id = getNewID(*tasks)
	newTask.title = title
	newTask.status = "TODO"

	*tasks = append(*tasks, newTask)
	saveTasks(*tasks)
	fmt.Println("Задача создана.")
}

func finishTask(tasks *[]Task, reader *bufio.Reader) {
	id, ok := readID(reader)
	if !ok {
		return
	}

	index := findTask(*tasks, id)
	if index == -1 {
		fmt.Printf("Error: задача с ID %d не найдена.\n", id)
		return
	}

	if (*tasks)[index].status == "DONE" {
		fmt.Printf("Error: задача %d уже выполнена.\n", id)
		return
	}

	(*tasks)[index].status = "DONE"
	saveTasks(*tasks)
	fmt.Println("Задача отмечена как выполненная.")
}

func removeTask(tasks *[]Task, reader *bufio.Reader) {
	id, ok := readID(reader)
	if !ok {
		return
	}

	index := findTask(*tasks, id)
	if index == -1 {
		fmt.Printf("Error: задача с ID %d не найдена.\n", id)
		return
	}

	*tasks = append((*tasks)[:index], (*tasks)[index+1:]...)
	saveTasks(*tasks)
	fmt.Println("Задача удалена.")
}

func readID(reader *bufio.Reader) (int, bool) {
	fmt.Print("Введите ID задачи: ")
	text := readLine(reader)
	id, err := strconv.Atoi(text)

	if err != nil || id < 1 {
		fmt.Println("Error: ID должен быть числом.")
		return 0, false
	}

	return id, true
}

func findTask(tasks []Task, id int) int {
	for i := 0; i < len(tasks); i++ {
		if tasks[i].id == id {
			return i
		}
	}
	return -1
}

func getNewID(tasks []Task) int {
	maxID := 0

	for i := 0; i < len(tasks); i++ {
		if tasks[i].id > maxID {
			maxID = tasks[i].id
		}
	}

	return maxID + 1
}

func printTasks(tasks []Task) {
	if len(tasks) == 0 {
		fmt.Println("Список задач пуст.")
		return
	}

	fmt.Println("+----+----------------------+-------------+")
	fmt.Println("| ID | Title                | Status      |")
	fmt.Println("+----+----------------------+-------------+")

	for i := 0; i < len(tasks); i++ {
		fmt.Printf("| %2d | %-20s | %-11s |\n", tasks[i].id, tasks[i].title, tasks[i].status)
	}

	fmt.Println("+----+----------------------+-------------+")
}

func loadTasks() []Task {
	file, err := os.Open("tasks.txt")
	if err != nil {
		return []Task{}
	}
	defer file.Close()

	tasks := []Task{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, ";", 3)

		if len(parts) < 3 {
			continue
		}

		id, err := strconv.Atoi(parts[0])
		if err != nil || id < 1 {
			continue
		}

		if parts[1] != "TODO" && parts[1] != "DONE" {
			continue
		}

		task := Task{}
		task.id = id
		task.status = parts[1]
		task.title = parts[2]
		tasks = append(tasks, task)
	}

	return tasks
}

func saveTasks(tasks []Task) {
	file, err := os.Create("tasks.txt")
	if err != nil {
		fmt.Println("Error: не удалось сохранить задачи.")
		return
	}
	defer file.Close()

	writer := bufio.NewWriter(file)

	for i := 0; i < len(tasks); i++ {
		fmt.Fprintf(writer, "%d;%s;%s\n", tasks[i].id, tasks[i].status, tasks[i].title)
	}

	writer.Flush()
}
