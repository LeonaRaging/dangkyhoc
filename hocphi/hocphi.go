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
		"hocphi",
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
	m := make(map[int]int)
	seen := make(map[string]bool) // ID cac thong bao da xu ly
	for d := range msgs {
		var msg common.Message
		if err := json.Unmarshal(d.Body, &msg); err != nil {
			log.Println("Json loi:", err)
			d.Nack(false, false)
			continue
		}
		if seen[msg.ID] {
			log.Printf("Bo qua thong bao trung %s", msg.ID)
			d.Ack(false)
			continue
		}
		seen[msg.ID] = true
		m[msg.Msv] += msg.Tin * 1100
		log.Printf("Hoc phi cua sinh vien %d la: %d", msg.Msv, m[msg.Msv])
		d.Ack(false)
	}
}
