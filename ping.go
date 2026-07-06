package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

// URLInfo описывает текущее состояние сайта в нашей таблице
type URLInfo struct {
	URL    string
	Status string
	Ping   time.Duration
}

// Result описывает структуру ответа из горутины
type Result struct {
	URLID  string
	Status string
	Ping   time.Duration
}

// Глобальная таблица (аналог URL_TABLE в Python)
var urlTable = map[string]*URLInfo{
	"url_1": {URL: "https://httpbin.org/status/200"},
	"url_2": {URL: "https://httpbin.org/delay/1"}, // Должен упасть по таймауту
	"url_3": {URL: "https://invalid-robot-url.local"},
}

func pingSite(client *http.Client, urlID string, url string, ch chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done() // Уменьшаем счетчик WaitGroup, когда функция завершится
	startTime := time.Now()

	// Делаем HTTP запрос
	resp, err := client.Get(url)
	if err != nil {
		// Если таймаут или ошибка сети — сайт OFFLINE
		ch <- Result{URLID: urlID, Status: "OFFLINE", Ping: 0}
		return
	}
	defer resp.Body.Close() // Обязательно закрываем тело ответа

	if resp.StatusCode == 200 {
		ping := time.Since(startTime) // time.Since автоматически считает разницу во времени
		ch <- Result{URLID: urlID, Status: "ONLINE", Ping: ping}
	} else {
		ch <- Result{URLID: urlID, Status: "OFFLINE", Ping: 0}
	}
}

func main() {
	// 1. Создаем HTTP-клиент ОДИН раз. Задаем жесткий таймаут в 500 миллисекунд.
	client := &http.Client{
		Timeout: 2000 * time.Millisecond,
	}

	for {
		fmt.Println("\n--- Проверка сайтов ---")

		var wg sync.WaitGroup
		// Создаем буферизированный канал для сбора результатов
		ch := make(chan Result, len(urlTable))

		// 2. Запускаем горутины (аналог создания тасок в Python)
		for id, data := range urlTable {
			wg.Add(1) // Увеличиваем счетчик ожидаемых задач
			go pingSite(client, id, data.URL, ch, &wg)
		}

		// 3. Ждем, пока все горутины отработают (аналог asyncio.gather)
		wg.Wait()
		close(ch) // Закрываем канал, так как писать туда больше некому

		// 4. Читаем результаты из канала и обновляем нашу таблицу в памяти
		for res := range ch {
			urlTable[res.URLID].Status = res.Status
			urlTable[res.URLID].Ping = res.Ping
		}

		// 5. Выводим статус в консоль
		for id, data := range urlTable {
			// В Go time.Duration красиво форматируется сам (например: 12.5ms)
			fmt.Printf("  %s: %s | Ping: %v\n", id, data.Status, data.Ping)
		}

		// Спим 3 секунды перед следующим циклом
		time.Sleep(3 * time.Second)
	}
}