package main

import (
	"encoding/json"
	"log"

	"dangkyhoc.com/common"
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

	q, err := ch.QueueDeclare(
		"email",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	err = ch.QueueBind(q.Name, "", "dangky", false, nil)
	if err != nil {
		log.Fatal(err)
	}

	msgs, err := ch.Consume(
		q.Name,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}
	for d := range msgs {
		var msg common.Message
		if err := json.Unmarshal(d.Body, &msg); err != nil {
			log.Println("Json loi:", err)
			d.Nack(false, false)
			continue
		}
		log.Printf("Da gui email cho sinh vien %d", msg.Msv)
		d.Ack(false)
	}
}
