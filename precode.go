package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Task ...
type Task struct {
	ID           string   `json:"id"`
	Description  string   `json:"description"`
	Note         string   `json:"note"`
	Applications []string `json:"applications"`
}

var tasks = map[string]Task{
	"1": {
		ID:          "1",
		Description: "Сделать финальное задание темы REST API",
		Note:        "Если сегодня сделаю, то завтра будет свободный день. Ура!",
		Applications: []string{
			"VS Code",
			"Terminal",
			"git",
		},
	},
	"2": {
		ID:          "2",
		Description: "Протестировать финальное задание с помощью Postmen",
		Note:        "Лучше это делать в процессе разработки, каждый раз, когда запускаешь сервер и проверяешь хендлер",
		Applications: []string{
			"VS Code",
			"Terminal",
			"git",
			"Postman",
		},
	},
}

// Ниже напишите обработчики для каждого эндпоинта
func GetAllTasksHandler(w http.ResponseWriter, r *http.Request) {
	// создал обработчик w - это то что мы отправляем клиенту
	// r - это сам запрос от клиента. * - мы указываем на оригинал запроса, чтобы работать на прямую с ним, а не с копией

	w.Header().Set("Content-type", "application/json")
	// w.Header() - берем заголовок ответа
	// .Set("Content-type", "application/json") - устанавливаем заголовок - Content-type
	// "application/json" - это тип данных которые мы отправляем клиенту тут это Json

	resp, err := json.Marshal(tasks) // превращаем все задачи в формат json то есть
	// сериализуем. resp - это результат, а err - если что то пошло не так
	if err != nil { // проверка на ошибку
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK) // устанавливаем статус ответа ОК все прошло четко
	w.Write(resp)                // отправляем клиенту наш json
}

func CreateTaskHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// та же логика что и get()

	var newTask Task // переменная для новой задачи которую пришлет нам клиент

	// Превращаем JSON из тела запроса в структуру Task
	err := json.NewDecoder(r.Body).Decode(&newTask) // NewDecoder - создаем декодер для тела запроса
	// Decode - делаем декод (запролняем переменную var newTask Task)
	// Символ & нужен, чтобы функция изменила сам объект newTask, а не его копию

	if err != nil { // если что то пошло не так
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	tasks[newTask.ID] = newTask // сохроняем задачу в мапу

	w.WriteHeader(http.StatusCreated) // Возвращаем статус 201 Created

}

func GetTaskByIDHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id := chi.URLParam(r, "id")
	// chi.URLParam - функция, которая достает параметр из URL
	// r - текущий HTTP запрос
	// "id" - имя параметра

	task, ok := tasks[id]
	if !ok {
		http.Error(w, "Задача с таким ID не найдена", http.StatusBadRequest)
		return
	}

	resp, err := json.Marshal(task)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(resp)
}

func DeleteTaskByIDHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id := chi.URLParam(r, "id")

	// проверяем есть ли задача
	_, ok := tasks[id] // _ это значение оно нам не нужно, а ок - это сам id
	if !ok {
		http.Error(w, "Задача с таким ID не найдена", http.StatusBadRequest)
		return
	}

	delete(tasks, id) // tasks - это то ОТКУДА удаляем id - это то ЧТО удаляем

	w.WriteHeader(http.StatusOK)
}

func main() {
	r := chi.NewRouter()

	// здесь регистрируйте ваши обработчики
	r.Get("/tasks", GetAllTasksHandler)

	r.Post("/tasks", CreateTaskHandler)

	r.Get("/tasks/{id}", GetTaskByIDHandler)

	r.Delete("/tasks/{id}", DeleteTaskByIDHandler)

	if err := http.ListenAndServe(":8080", r); err != nil {
		fmt.Printf("Ошибка при запуске сервера: %s", err.Error())
		return
	}
}
