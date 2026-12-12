package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"dangkyhoc.com/common"
	"github.com/google/uuid"
	"github.com/rabbitmq/amqp091-go"
)

func main() {
	conn, err := amqp091.Dial("amqp://guest:guest@localhost:5672")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer ch.Close()

	err = ch.ExchangeDeclare(
		"dangky",
		"fanout",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	var t int
	var message, prev common.Message

	for {
		fmt.Println("Ban muon lam gi?")
		fmt.Println("1: Dang ky mon")
		fmt.Println("2: Gui lai lan dang ky gan nhat")

		_, err = fmt.Scan(&t)

		if err != nil {
			fmt.Println("Input error:", err)
			return
		}

		if t == 1 {
			fmt.Println("Nhap ma sinh vien, ma mon hoc va so tin chi")
			_, err = fmt.Scan(&message.Msv, &message.Mon, &message.Tin)
			if err != nil {
				fmt.Println("Input error:", err)
				return
			}
			message.ID = uuid.NewString()

			body, err := json.Marshal(message)
			if err != nil {
				log.Fatal(err)
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			err = ch.PublishWithContext(ctx,
				"dangky",
				"",
				false,
				false,
				amqp091.Publishing{
					ContentType:  "application/json",
					DeliveryMode: amqp091.Persistent,
					MessageId:    message.ID,
					Body:         body,
				},
			)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Println("Da gui:", string(body))
			prev = message
		} else {
			body, err := json.Marshal(prev)
			if err != nil {
				log.Fatal(err)
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			err = ch.PublishWithContext(ctx,
				"dangky",
				"",
				false,
				false,
				amqp091.Publishing{
					ContentType:  "application/json",
					DeliveryMode: amqp091.Persistent,
					MessageId:    prev.ID,
					Body:         body,
				},
			)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Println("Da gui:", string(body))
		}

	}

}
