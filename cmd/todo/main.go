// main package
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/alexander-pogorelov/go-basic-homeworks/internal/cli"
	"github.com/alexander-pogorelov/go-basic-homeworks/internal/events"
	"github.com/alexander-pogorelov/go-basic-homeworks/internal/logger"
	"github.com/alexander-pogorelov/go-basic-homeworks/internal/model"
	"github.com/alexander-pogorelov/go-basic-homeworks/internal/storage"
	"github.com/alexander-pogorelov/go-basic-homeworks/internal/worker"
)

var ErrInvalidID = errors.New("ID должен быть целым числом")

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	bus := events.NewEventBus(16)
	log := logger.StdLogger{}

	store := storage.NewMemoryStorage(nil)
	storage.Seed(store)
	store.SetEventBus(bus)

	pool := worker.NewPool(3, 16)
	pool.Start(ctx)

	processingDone := make(chan struct{})
	go func() {
		defer close(processingDone)

		eventsCh := bus.EventChannel()
		resultsCh := pool.ResultChannel()
		doneCh := pool.DoneChannel()

		for {
			select {
			case <-ctx.Done():
				eventsCh = nil
				resultsCh = nil
				doneCh = nil

			case ev, ok := <-eventsCh:
				if !ok {
					eventsCh = nil
					continue
				}
				log.Log(ev)

			case task, ok := <-resultsCh:
				if !ok {
					resultsCh = nil
					continue
				}
				if err := store.Update(&task); err != nil {
					fmt.Println("Ошибка обновления:", err)
				}

			case _, ok := <-doneCh:
				if !ok {
					doneCh = nil
					continue
				}
			}

			if eventsCh == nil && resultsCh == nil && doneCh == nil {
				return
			}
		}
	}()

	scanner := bufio.NewScanner(os.Stdin)
	runErr := run(ctx, store, pool, scanner)

	if runErr != nil {
		if errors.Is(runErr, io.EOF) {
			fmt.Println("Ввод закончился, выходим.")
		} else if !errors.Is(runErr, ctx.Err()) {
			fmt.Println("Ошибка:", runErr)
		}
	}

	fmt.Println()
	fmt.Println("Завершение работы...")

	pool.CloseJobs()
	stop()
	pool.Wait()
	<-processingDone
	bus.Close()

	submitted, processed, timedOut := pool.Stats()
	fmt.Println()
	fmt.Println("Итоговая статистика:")
	fmt.Printf("   Отправлено на обработку : %d\n", submitted)
	fmt.Printf("   Успешно обработано      : %d\n", processed)
	fmt.Printf("   Превышен таймаут        : %d\n", timedOut)

	fmt.Println()
	fmt.Println("Приложение корректно завершено.")
}

func run(ctx context.Context, store *storage.MemoryStorage, pool *worker.Pool, scanner *bufio.Scanner) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		printMenu()
		command, err := readLine(ctx, scanner)
		if err != nil {
			return err
		}
		switch command {
		case "1":
			if err := handleListAll(store); err != nil {
				return err
			}
		case "2":
			if err := handleListByID(ctx, store, scanner); err != nil {
				return err
			}
		case "3":
			if err := updateTaskStatus(ctx, store, scanner); err != nil {
				return err
			}
		case "4":
			if err := deleteTask(ctx, store, scanner); err != nil {
				return err
			}
		case "5":
			if err := handleListByStatus(ctx, store, scanner); err != nil {
				return err
			}
		case "6":
			if err := addTask(ctx, store, scanner); err != nil {
				return err
			}
		case "7":
			if err := handleNewTasks(store, pool); err != nil {
				return err
			}
		case "8":
			fmt.Println("Выход.")
			return nil
		default:
			fmt.Printf("Неизвестная команда %q. Введите 1–8.\n", command)
		}
	}
}

func printMenu() {
	fmt.Println()
	fmt.Println("Меню:")
	fmt.Println("  1 - показать все задачи")
	fmt.Println("  2 - показать задачу по ID")
	fmt.Println("  3 - изменить статус задачи")
	fmt.Println("  4 - удалить задачу")
	fmt.Println("  5 - отфильтровать задачи по статусам")
	fmt.Println("  6 - добавить новую задачу")
	fmt.Println("  7 - обработать все задачи со статусом «новая»")
	fmt.Println("  8 - выйти")
	fmt.Print("Выберите пункт: ")
}

func readLine(ctx context.Context, scanner *bufio.Scanner) (string, error) {
	type result struct {
		text string
		err  error
	}

	resCh := make(chan result, 1)
	go func() {
		s, ok := cli.ReadLine(scanner)
		if !ok {
			resCh <- result{err: io.EOF}
			return
		}
		resCh <- result{text: s}
	}()

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case res := <-resCh:
		return res.text, res.err
	}
}

func readTaskID(ctx context.Context, scanner *bufio.Scanner) (int, error) {
	raw, err := readLine(ctx, scanner)
	if err != nil {
		return 0, err
	}
	id, err := strconv.Atoi(raw)
	if err != nil {
		return 0, ErrInvalidID
	}
	return id, nil
}

func handleListAll(store *storage.MemoryStorage) error {
	fmt.Println()
	fmt.Println("Все задачи:")
	cli.PrintTasks(store.GetAll())
	return nil
}

func handleListByID(ctx context.Context, store *storage.MemoryStorage, scanner *bufio.Scanner) error {
	fmt.Println()
	fmt.Print("Введите ID задачи: ")
	n, err := readTaskID(ctx, scanner)
	if err != nil {
		return handleError(err)
	}
	t, err := store.GetByID(n)
	if err != nil {
		return handleError(err)
	}
	cli.PrintTasks([]*model.Task{t})
	return nil
}

func handleNewTasks(store *storage.MemoryStorage, pool *worker.Pool) error {
	tasks := store.FilterByStatus(model.StatusNew)
	if len(tasks) == 0 {
		fmt.Println("Нет задач со статусом «новая».")
		return nil
	}
	fmt.Printf("Отправлено на обработку: %d\n", len(tasks))
	for _, t := range tasks {
		pool.Submit(*t)
	}
	return nil
}

func updateTaskStatus(ctx context.Context, store *storage.MemoryStorage, scanner *bufio.Scanner) error {
	fmt.Println()
	fmt.Print("Введите ID задачи: ")
	n, err := readTaskID(ctx, scanner)
	if err != nil {
		return handleError(err)
	}
	t, err := store.GetByID(n)
	if err != nil {
		return handleError(err)
	}
	fmt.Println()
	fmt.Print("Выберите статус: ")
	status, err := readLine(ctx, scanner)
	if err != nil {
		return handleError(err)
	}
	if !model.IsStatusValid(status) {
		fmt.Println("Выбран невалидный статус")
		cli.PrintValidStatuses()
		return nil
	}
	if err := t.Update(t.Title(), status); err != nil {
		return handleError(err)
	}
	if err := store.Update(t); err != nil {
		return handleError(err)
	}
	fmt.Println("Задача успешно обновлена.")
	return nil
}

func deleteTask(ctx context.Context, store *storage.MemoryStorage, scanner *bufio.Scanner) error {
	fmt.Println()
	fmt.Print("Введите ID задачи: ")
	n, err := readTaskID(ctx, scanner)
	if err != nil {
		return handleError(err)
	}
	if err := store.Delete(n); err != nil {
		return handleError(err)
	}
	fmt.Println("Задача успешно удалена.")
	return nil
}

func handleListByStatus(ctx context.Context, store *storage.MemoryStorage, scanner *bufio.Scanner) error {
	fmt.Println()
	fmt.Print("Выберите статус: ")
	status, err := readLine(ctx, scanner)
	if err != nil {
		return handleError(err)
	}
	if !model.IsStatusValid(status) {
		fmt.Println("Выбран невалидный статус")
		cli.PrintValidStatuses()
		return nil
	}
	cli.PrintTasksByStatus(store, model.CastToStatus(status))
	return nil
}

func addTask(ctx context.Context, store *storage.MemoryStorage, scanner *bufio.Scanner) error {
	fmt.Println()
	fmt.Print("Введите название задачи: ")
	title, err := readLine(ctx, scanner)
	if err != nil {
		return handleError(err)
	}
	fmt.Print("Введите статус задачи: ")
	status, err := readLine(ctx, scanner)
	if err != nil {
		return handleError(err)
	}
	t, err := model.NewTask(title, status)
	switch {
	case err == nil:
		store.Add(t)
		fmt.Println("Задача успешно добавлена.")
	case errors.Is(err, model.ErrEmptyTitle):
		fmt.Println("Ошибка! Вы не ввели название задачи.")
	case errors.Is(err, model.ErrTitleTooLong):
		fmt.Println("Ошибка! Название задачи длиннее 100 символов.")
	case errors.Is(err, model.ErrInvalidStatus):
		fmt.Println("Ошибка! Невалидный статус задачи.")
		cli.PrintValidStatuses()
	default:
		fmt.Println("Ошибка:", err)
	}
	return nil
}

func handleError(err error) error {
	switch {
	case errors.Is(err, io.EOF):
		return err
	case errors.Is(err, ErrInvalidID):
		fmt.Println("Вы ввели не число.")
		return nil
	case errors.Is(err, storage.ErrTaskNotFound):
		fmt.Println("Задача не найдена")
		return nil
	default:
		fmt.Println(err)
		return nil
	}
}
