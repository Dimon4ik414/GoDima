package modifiers

import (
    "financialExchange/enum"
    "time"
)

//функция обертки которая необходима для анонимной функции в качестве аргумента  
func ModifierForOrder(sellerQuantity float64) func(enum.Order) enum.Order {
    return func(order enum.Order) enum.Order {
        order.Filled += sellerQuantity

        if order.Filled >= order.Quantity {
            order.Status = enum.OrderStatusFilled
        } else {
            order.Status = enum.OrderStatusPartiallyFilled
        }
        return order
    }
}


func Mutate(quantityTrade float64) func(valueSell, valueBuy *enum.Order) error {
	return func(valueSell, valueBuy *enum.Order) error {
		now := time.Now().UTC()

		valueSell.Filled += quantityTrade
		valueSell.UpdatedAt = now
		if valueSell.Filled >= valueSell.Quantity {
			valueSell.Status = enum.OrderStatusFilled
		} else {
			valueSell.Status = enum.OrderStatusPartiallyFilled
		}

		valueBuy.Filled += quantityTrade
		valueBuy.UpdatedAt = now
		if valueBuy.Filled >= valueBuy.Quantity {
			valueBuy.Status = enum.OrderStatusFilled
		} else {
			valueBuy.Status = enum.OrderStatusPartiallyFilled
		}

		return nil
	}
    
}
