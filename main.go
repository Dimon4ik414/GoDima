package main

import (
	"errors"
	"financialExchange/enum"
	"financialExchange/modifiers"
	"financialExchange/storage"
	"fmt"
	"log/slog"
	"os"
	"time"
	"uuid"
)

func main() {
	options := slog.HandlerOptions{
		Level: slog.LevelInfo,
	}
	handler := slog.NewJSONHandler(os.Stdout, &options)
	logger := slog.New(handler)

	orderStorage := storage.NewStore[uuid.UUID, enum.Order](100)
	tradeStorage := storage.NewStore[uuid.UUID, enum.Trade](100)

	uuidOrder1 := uuid.NewV7()
	uuidOrder2 := uuid.NewV7()

	orderBuy := enum.Order{
		ID:        uuidOrder1,
		TraderID:  uuid.NewV4(),
		Side:      enum.SideBuy,
		Type:      enum.OrderTypeLimit,
		Symbo:     "USD",
		Price:     1000.00,
		Quantity:  2.00,
		Filled:    0.00,
		Status:    enum.OrderStatusNew,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	orderSell := enum.Order{
		ID:        uuidOrder2,
		TraderID:  uuid.NewV4(),
		Side:      enum.SideSell,
		Type:      enum.OrderTypeLimit,
		Symbo:     "USD",
		Price:     1000.00,
		Quantity:  2.00,
		Filled:    0.00,
		Status:    enum.OrderStatusNew,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	fmt.Scanln()
	orderStorage.Put(uuidOrder1, orderBuy)
	orderStorage.Put(uuidOrder2, orderSell)

	fmt.Scanln()
	trade, err := matchOrders(orderStorage, tradeStorage, uuidOrder1, uuidOrder2, logger)
	if err != nil {
		switch {
		case errors.Is(err, enum.ErrPriceMismatch):
			logger.Info("Сделка отложена: цены не сошлись")
		case errors.Is(err, enum.ErrNotFound):
			logger.Error("Ордер не найден", slog.Any("error", err))
		default:
			logger.Warn("Сделка не выполнена", slog.Any("error", err))
		}
		fmt.Scanln()
		return
	}

	logger.Info("Зарегистрирована сделка", slog.Any("trade", trade))

	fmt.Scanln()
	fmt.Scanln()
}

func matchOrders(
	storage *storage.Store[uuid.UUID, enum.Order],
	tradeStorage *storage.Store[uuid.UUID, enum.Trade],
	buyID, sellID uuid.UUID,
	logger *slog.Logger,
) (enum.Trade, error) {
	// Получение ордера на покупку и продажу из хранилища
	buyOrder, buyOk := storage.Get(buyID)
	if !buyOk {
		logger.Error("Ордер на покупку не найден", slog.String("buyID", buyID.String()))
		return enum.Trade{}, fmt.Errorf("поиск buyOrder (%s): %w", buyID, enum.ErrNotFound)
	}

	sellOrder, sellOk := storage.Get(sellID)
	if !sellOk {
		logger.Error("Ордер на продажу не найден", slog.String("sellID", sellID.String()))
		return enum.Trade{}, fmt.Errorf("поиск sellOrder (%s): %w", sellID, enum.ErrNotFound)
	}

	// Проверка совпадений торговых валют
	if buyOrder.Symbo != sellOrder.Symbo {
		logger.Warn("Сделка не может быть осуществлена в связи несовпадением валют")
		return enum.Trade{}, enum.ErrSymbolMismatch
	}

	// Проверка что оба ордера еще не исполнены до конца
	if buyOrder.Status == enum.OrderStatusFilled || sellOrder.Status == enum.OrderStatusFilled {
		logger.Warn("Заказы уже завершены")
		return enum.Trade{}, enum.ErrOrderAlreadyFilled
	}

	// Проверка что цена покупателя не ниже цены продавца
	if buyOrder.Price < sellOrder.Price {
		logger.Info("Сделка не может быть совершена из-за несовпадения цен")
		return enum.Trade{}, enum.ErrPriceMismatch
	}

	// Определение объема сделки
	quantityTrade := min(buyOrder.Remaining(), sellOrder.Remaining())
	if quantityTrade <= 0 {
		return enum.Trade{}, enum.ErrZeroQuantity
	}

	// Обновление остатков и статусов обоих ордеров в хранилище
	updatedBuyOrder, err := storage.Update(buyID, modifiers.ModifierForOrder(quantityTrade))
	if err != nil {
		logger.Error("Произошла ошибка при обновлении buyOrder", slog.Any("error", err))
		return enum.Trade{}, fmt.Errorf("обновление buyOrder (%s): %w", buyID, err)
	}

	updatedSellOrder, err := storage.Update(sellID, modifiers.ModifierForOrder(quantityTrade))
	if err != nil {
		logger.Error("Произошла ошибка при обновлении sellOrder", slog.Any("error", err))
		return enum.Trade{}, fmt.Errorf("обновление sellOrder (%s): %w", sellID, err)
	}

	// Создание структуры сделки
	trade := enum.Trade{
		ID:          uuid.NewV7(),
		Symbol:      buyOrder.Symbo,
		BuyOrderID:  buyOrder.ID,
		SellOrderID: sellOrder.ID,
		BuyerID:     buyOrder.TraderID,
		SellerID:    sellOrder.TraderID,
		Price:       sellOrder.Price,
		Quantity:    quantityTrade,
		ExecutedAt:  time.Now().UTC(),
	}

	tradeStorage.Put(trade.ID, trade)

	// Логирование итогов обновления и детали совершенной сделки
	logger.Info("Заявки обновлены", "buy_order", updatedBuyOrder, "sell_order", updatedSellOrder)
	logger.Info("Сделка успешно проведена",
		slog.Any("trade", trade),
		slog.Float64("quantity", quantityTrade),
		slog.Any("buy_order", updatedBuyOrder),
		slog.Any("sell_order", updatedSellOrder),
	)

	return trade, nil
}