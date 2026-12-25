package main

// order struct

// struct is like a blueprint

import (
	"fmt"
	"time"
)

type Order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time // nanosecond precision
}

func newOrder(id string,amount float32,status string) *Order {
	var order Order = Order{
		id:     id,
		amount: amount,
		status: status,
	}
	return &order
}
// lets connect a method to struct

func (O *Order) changeStatus(status string){
	O.status = status
}

func main() {
	// if you dont set any field, default value is zero value acc dtype
	
	// order.createdAt = time.Now()

	// fmt.Println("Order Struct", order)

	// order.changeStatus("Unpaid")

	// fmt.Println(order)

	myOrder := newOrder("1",30.50,"received")

	fmt.Println(myOrder.amount)


}
