package modifiers

import (
    "financialExchange/enum"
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


func Mutate(valueSell, valueBuy *enum.Order) error {// вычисляет доступный объем сделки между двумя ордерами и обновляет их остатки и статусы
	// Определяем объем сделки как минимальный доступный остаток из двух ордеров
	quantityTrade := min(valueSell.Quantity, valueBuy.Quantity)
	if quantityTrade <= 0 {
		return enum.ErrZeroQuantity
	}

	// Списываем объем сделки и обновляем статусы у продавца и покупателя
	valueSell.Fill(quantityTrade)
	valueBuy.Fill(quantityTrade)

	return nil
}
