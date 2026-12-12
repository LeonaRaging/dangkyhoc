package main

import (
	"container/list"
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
		"tkb",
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
	m := make(map[int]*list.List)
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
		if m[msg.Msv] == nil {
			m[msg.Msv] = list.New()
		}
		m[msg.Msv].PushBack(msg.Mon)
		log.Printf("Cac mon hoc cua sinh vien %d:\n", msg.Msv)
		for e := m[msg.Msv].Front(); e != nil; e = e.Next() {
			log.Println(e.Value)
		}
		d.Ack(false)
	}
}
