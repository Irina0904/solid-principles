package main

import (
	"example/solid/internal/notification"
	"example/solid/internal/repository"
	"example/solid/internal/repository/model"
	"example/solid/internal/service"
	"fmt"
	"log"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
    // Инициализируем базу данных SQLite
	sqliteInitializer, err := repository.NewSQLiteInitializer()
	if err != nil {
		log.Fatal(err)
	}
    // Создаем структуру для работы с БД
    // Здесь мы используем наш интерфейс DBInitializer
    // поэтому можно подключиться и к другой БД SQL
	sqlLiteRepo := repository.NewSQLRepository(sqliteInitializer)
    // Подключаемся к БД SQLite
	sqlLiteRepo.InitDB()
	defer sqlLiteRepo.Initializer.Close()

    // Структура для топравки сообщеий на электронную почту
	emailSender := notification.NewEmailSender()
    // Структура для топравки сообщеий по смс
	smsSender := notification.NewSMSSender()

    // Первый сервис отправляет уведомления на электронную почту
	emailOrderService := service.NewOrderService(sqlLiteRepo, emailSender)
    // Второй сервис отправляет уведомления по смс
	smsOrderService := service.NewOrderService(sqlLiteRepo, smsSender)

    // Создаем заказы
	orderOne := model.Order{
		Customer: "Алексей",
		Products: []string{"торт манго маракуйя", "зефир"},
		Total:    200,
	}

	orderTwo := model.Order{
		Customer: "Настя",
		Products: []string{"сыр фета", "мидии"},
		Total:    1500,
	}

    // Обрабатываем заказы: 
    // * добаляем заказ в базу данных 
    // * отправляем уведомления по выбранному каналу
    // Код самого сервиса при этом не меняется
	emailSender.SetMessage(fmt.Sprintf("Вы заказали: %v\nВаш заказ принят!", strings.Join(orderOne.Products, ", ")))
	err = emailOrderService.ProcessOrder(orderOne)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to process order %d: %v", orderOne.ID, err))
	}

	smsSender.SetMessage(fmt.Sprintf("Вы заказали: %v\nВаш заказ принят!", strings.Join(orderTwo.Products, ", ")))
	err = smsOrderService.ProcessOrder(orderTwo)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to process order %d: %v", orderTwo.ID, err))
	}
}
