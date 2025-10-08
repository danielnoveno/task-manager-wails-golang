package main

import (
	"context"
	"fmt"
	"log"

	"errors"
	"time"

	"encoding/json"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct represents the main application
// type App struct {
//     ctx context.Context
// }

// NewApp creates a new App application struct
// func NewApp() *App {
//     return &App{}
// }

// startup is called when the app starts and the context is saved
// func (a *App) startup(ctx context.Context) {
//     a.ctx = ctx
// }

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
    return fmt.Sprintf("Hello %s, It's show time!", name)
}

type Task struct {
    ID          int       `json:"id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
    Completed   bool      `json:"completed"`
    CreatedAt   time.Time `json:"createdAt"`
}

type App struct {
    ctx   context.Context
    tasks []Task
    nextID int
}

func NewApp() *App {
    return &App{
        tasks:  make([]Task, 0),
        nextID: 1,
    }
}

// CreateTask adds a new task to the list
func (a *App) CreateTask(title, description string) Task {
    task := Task{
        ID:          a.nextID,
        Title:       title,
        Description: description,
        Completed:   false,
        CreatedAt:   time.Now(),
    }
    
    a.tasks = append(a.tasks, task)
    a.nextID++
    
    return task
}

// GetTasks returns all tasks
func (a *App) GetTasks() []Task {
    return a.tasks
}

// ToggleTask switches the completed status of a task
func (a *App) ToggleTask(taskID int) error {
    for i := range a.tasks {
        if a.tasks[i].ID == taskID {
            a.tasks[i].Completed = !a.tasks[i].Completed
            return nil
        }
    }
    return errors.New("task not found")
}

// DeleteTask removes a task from the list
func (a *App) DeleteTask(taskID int) error {
    for i, task := range a.tasks {
        if task.ID == taskID {
            a.tasks = append(a.tasks[:i], a.tasks[i+1:]...)
            return nil
        }
    }
    return errors.New("task not found")
}

// SaveTasksToFile exports tasks to a JSON file
func (a *App) SaveTasksToFile() (string, error) {
    homeDir, err := os.UserHomeDir()
    if err != nil {
        return "", err
    }
    
    filePath := filepath.Join(homeDir, "tasks.json")
    
    data, err := json.MarshalIndent(a.tasks, "", "  ")
    if err != nil {
        return "", err
    }
    
    err = os.WriteFile(filePath, data, 0644)
    if err != nil {
        return "", err
    }
    
    return filePath, nil
}

// LoadTasksFromFile imports tasks from a JSON file
func (a *App) LoadTasksFromFile(filePath string) error {
    data, err := os.ReadFile(filePath)
    if err != nil {
        return err
    }
    
    var loadedTasks []Task
    err = json.Unmarshal(data, &loadedTasks)
    if err != nil {
        return err
    }
    
    a.tasks = loadedTasks
    
    // Update nextID to avoid conflicts
    maxID := 0
    for _, task := range a.tasks {
        if task.ID > maxID {
            maxID = task.ID
        }
    }
    a.nextID = maxID + 1
    
    return nil
}

func (a *App) startup(ctx context.Context) {
    a.ctx = ctx
    log.Println("Application started")
    
    // Load tasks from file on startup
    homeDir, _ := os.UserHomeDir()
    tasksFile := filepath.Join(homeDir, "tasks.json")
    
    if _, err := os.Stat(tasksFile); err == nil {
        err := a.LoadTasksFromFile(tasksFile)
        if err != nil {
            log.Printf("Failed to load tasks: %v", err)
        }
    }
}

func (a *App) shutdown(ctx context.Context) {
    log.Println("Application shutting down")
    
    // Auto-save tasks on shutdown
    _, err := a.SaveTasksToFile()
    if err != nil {
        log.Printf("Failed to save tasks: %v", err)
    }
}

// MinimizeWindow minimizes the application window
func (a *App) MinimizeWindow() {
    runtime.WindowMinimise(a.ctx)
}

// MaximizeWindow maximizes the application window
func (a *App) MaximizeWindow() {
    runtime.WindowMaximise(a.ctx)
}

// SetWindowTitle changes the window title
func (a *App) SetWindowTitle(title string) {
    runtime.WindowSetTitle(a.ctx, title)
}

// ShowMessageDialog displays a native message dialog
func (a *App) ShowMessageDialog(title, message string) {
    runtime.MessageDialog(a.ctx, runtime.MessageDialogOptions{
        Type:    runtime.InfoDialog,
        Title:   title,
        Message: message,
    })
}
