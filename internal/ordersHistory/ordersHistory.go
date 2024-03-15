package ordersHistory

import (
	"BybitSoft/internal/api"
	"BybitSoft/internal/config"
	"BybitSoft/internal/handler"
	"BybitSoft/internal/lib/logger"
	"BybitSoft/internal/utils"
	"encoding/json"
	"fmt"
	"github.com/gookit/slog"
	"github.com/xuri/excelize/v2"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type AccountOrdersHistory struct {
	Name   string
	Email  string
	Orders []api.Order
}

const moduleName = "OrdersHistory"

func StarterOrdersHistory(tasks *[]api.RequestData, cfg *config.Config) {
	const op = "ordersHistory.StarterOrdersHistory"
	var wg sync.WaitGroup
	var m sync.Mutex

	count := 0
	logger.SetupModuleLogger(moduleName, cfg.Debug)
	tasksCount := len(*tasks)

	slog.Info("App is running")
	slog.Info("Total account:", tasksCount)
	slog.Info("Task:\t", moduleName)
	utils.LogCfg(*cfg)

	successesCount := 0
	var ordersHistory []AccountOrdersHistory

	for _, task := range *tasks {

		go startOrdersHistory(task, *cfg, &wg, &m, &successesCount, &ordersHistory)
		count += 1

		wg.Add(1)
		if cfg.Thread == 1 {
			wg.Wait()
			if cfg.Delay != 0 {
				sleep := utils.GetTimeSleep(*cfg)
				slog.Info("Sleep: ", sleep.Seconds(), "seconds")
				time.Sleep(sleep)
			}
		} else if count%cfg.Thread == 0 || (tasksCount == count && count < cfg.Thread) {
			wg.Wait()
		}
	}
	wg.Wait()
	slog.Info("Success:", successesCount, "/", tasksCount)

	path, err := writeExcel(ordersHistory)
	if err != nil {
		slog.Error("Cannot create excel file", fmt.Errorf("%s: %w", op, err))
		return
	}

	cmd := exec.Command("cmd", "/"+string(path[0]), "start", path)
	err = cmd.Start()
	if err != nil {
		slog.Error("Cannot open excel file", fmt.Errorf("%s: %w", op, err))
	}
}

func startOrdersHistory(task api.RequestData, cfg config.Config, wg *sync.WaitGroup, m *sync.Mutex, success *int, orders *[]AccountOrdersHistory) {
	defer wg.Done()
	const op = "ordersHistory.startOrdersHistory"

	symbol := strings.ReplaceAll(cfg.OrdersHistory.CoinPair, "-", "")
	body, err := api.GetOrders(task, symbol, "", strconv.Itoa(cfg.OrdersHistory.AmountOrders))
	if err != nil {
		handler.OutputErr("Cannot get orders history", task.Email, err, op)
		return
	}

	var ordersHistory api.OrdersResponse
	err = json.Unmarshal(body, &ordersHistory)
	if err != nil {
		handler.OutputErr("Cannot unmarshal orders into ordersHistory", task.Email, err, op)
		return
	}

	err = ordersHistory.CheckSuccess()
	if err != nil {
		handler.OutputErr("", task.Email, err, op)
		return
	}

	var accountOrdersHistory AccountOrdersHistory
	accountOrdersHistory.Name = task.Name
	accountOrdersHistory.Email = task.Email
	accountOrdersHistory.Orders = ordersHistory.Orders

	message := "Success! Information on all orders"
	if cfg.OrdersHistory.CoinPair != "" {
		message += " on the pair " + cfg.OrdersHistory.CoinPair
	}
	message += " received. Email: "
	m.Lock()
	*orders = append(*orders, accountOrdersHistory)
	*success += 1
	slog.Info(message, task.Email)
	m.Unlock()

}

func writeExcel(ordersHistory []AccountOrdersHistory) (string, error) {
	headings := []string{"Торговая пара", "Количество токенов", "Исполненное количество", "Средняя цена", "Стоимость ордера (с коммисией)", "Тип ордера"}
	var err error
	f := excelize.NewFile()
	defer func() {
		err = f.Close()
	}()
	index, err := f.NewSheet("Main")
	if err != nil {
		return "", err
	}
	f.SetActiveSheet(index)
	err = f.SetSheetRow("Main", "A1", &[]string{"Name", "Email"})
	err = f.SetSheetRow("Main", "C1", &headings)
	if err != nil {
		return "", err
	}

	sort.Slice(ordersHistory, func(i, j int) (less bool) {
		return ordersHistory[i].Name < ordersHistory[j].Name
	})

	lineNumber := 2
	for _, accountOrders := range ordersHistory {
		for _, order := range accountOrders.Orders {
			var execValue string
			if order.CumExecValue == "" {
				execValue = fmt.Sprint(utils.CastToFloat64(order.CumExecQty) * utils.CastToFloat64(order.AvgPrice))
			} else {
				execValue = order.CumExecValue
			}
			line := []string{accountOrders.Name, accountOrders.Email, order.Symbol, strings.ReplaceAll(fmt.Sprint(order.Qty), ".", ","),
				strings.ReplaceAll(fmt.Sprint(order.CumExecQty), ".", ","), strings.ReplaceAll(fmt.Sprint(order.AvgPrice), ".", ","), strings.ReplaceAll(execValue, ".", ","), order.Side}
			cell := "A" + strconv.Itoa(lineNumber)
			err = f.SetSheetRow("Main", cell, &line)
			if err != nil {
				return "", err
			}
			lineNumber++
		}
	}

	now := time.Now()
	pathFile := "output/" + moduleName + "/" + now.Format("02.01") + "/" + strconv.Itoa(int(now.Unix())) + ".xlsx"
	if err = f.SaveAs(pathFile); err != nil {
		return "", err
	}
	absPath, err := filepath.Abs(pathFile)
	if err != nil {
		return "", err
	}
	return absPath, err
}
