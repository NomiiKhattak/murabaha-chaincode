package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

type SmartContract struct {
	contractapi.Contract
}

type MurabahaContract struct {
	ID             string `json:"ID"`
	Customer       string `json:"Customer"`
	Bank           string `json:"Bank"`
	AssetType      string `json:"AssetType"`
	CostPrice      int    `json:"CostPrice"`
	SalePrice      int    `json:"SalePrice"`
	Profit         int    `json:"Profit"`
	Installments   int    `json:"Installments"`
	PaidAmount     int    `json:"PaidAmount"`
	RemainingAmount int   `json:"RemainingAmount"`
	Status         string `json:"Status"`
	CreatedAt      string `json:"CreatedAt"`
}

func (s *SmartContract) CreateMurabaha(ctx contractapi.TransactionContextInterface, id string, customer string, bank string, assetType string, costPrice string, profitMargin string, installments string) error {

	exists, err := ctx.GetStub().GetState(id)
	if err != nil {
		return fmt.Errorf("failed to read from ledger: %v", err)
	}
	if exists != nil {
		return fmt.Errorf("murabaha contract %s already exists", id)
	}

	costPriceInt, err := strconv.Atoi(costPrice)
	if err != nil {
		return fmt.Errorf("invalid cost price: %v", err)
	}

	profitMarginInt, err := strconv.Atoi(profitMargin)
	if err != nil {
		return fmt.Errorf("invalid profit margin: %v", err)
	}

	installmentsInt, err := strconv.Atoi(installments)
	if err != nil {
		return fmt.Errorf("invalid installments: %v", err)
	}

	profit := (costPriceInt * profitMarginInt) / 100
	salePrice := costPriceInt + profit

	contract := MurabahaContract{
		ID:              id,
		Customer:        customer,
		Bank:            bank,
		AssetType:       assetType,
		CostPrice:       costPriceInt,
		SalePrice:       salePrice,
		Profit:          profit,
		Installments:    installmentsInt,
		PaidAmount:      0,
		RemainingAmount: salePrice,
		Status:          "active",
		CreatedAt:       time.Now().Format("2006-01-02 15:04:05"),
	}

	contractJSON, err := json.Marshal(contract)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(id, contractJSON)
}

func (s *SmartContract) MakePayment(ctx contractapi.TransactionContextInterface, id string, amount string) error {

	amountInt, err := strconv.Atoi(amount)
	if err != nil {
		return fmt.Errorf("invalid amount: %v", err)
	}
	if amountInt <= 0 {
		return fmt.Errorf("payment amount must be greater than zero")
	}

	contractJSON, err := ctx.GetStub().GetState(id)
	if err != nil {
		return fmt.Errorf("failed to read contract: %v", err)
	}
	if contractJSON == nil {
		return fmt.Errorf("contract %s does not exist", id)
	}

	var contract MurabahaContract
	err = json.Unmarshal(contractJSON, &contract)
	if err != nil {
		return err
	}

	if contract.Status == "completed" {
		return fmt.Errorf("contract %s is already completed", id)
	}

	if amountInt > contract.RemainingAmount {
		amountInt = contract.RemainingAmount
	}

	contract.PaidAmount += amountInt
	contract.RemainingAmount -= amountInt

	if contract.RemainingAmount == 0 {
		contract.Status = "completed"
	}

	updatedJSON, err := json.Marshal(contract)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(id, updatedJSON)
}

func (s *SmartContract) GetContract(ctx contractapi.TransactionContextInterface, id string) (*MurabahaContract, error) {

	contractJSON, err := ctx.GetStub().GetState(id)
	if err != nil {
		return nil, fmt.Errorf("failed to read contract: %v", err)
	}
	if contractJSON == nil {
		return nil, fmt.Errorf("contract %s does not exist", id)
	}

	var contract MurabahaContract
	err = json.Unmarshal(contractJSON, &contract)
	if err != nil {
		return nil, err
	}

	return &contract, nil
}

func (s *SmartContract) GetContractsByCustomer(ctx contractapi.TransactionContextInterface, customer string) ([]*MurabahaContract, error) {

	resultsIterator, err := ctx.GetStub().GetStateByRange("", "")
	if err != nil {
		return nil, err
	}
	defer resultsIterator.Close()

	var contracts []*MurabahaContract
	for resultsIterator.HasNext() {
		queryResponse, err := resultsIterator.Next()
		if err != nil {
			return nil, err
		}

		var contract MurabahaContract
		err = json.Unmarshal(queryResponse.Value, &contract)
		if err != nil {
			return nil, err
		}

		if contract.Customer == customer {
			contracts = append(contracts, &contract)
		}
	}

	return contracts, nil
}

func main() {
	chaincode, err := contractapi.NewChaincode(&SmartContract{})
	if err != nil {
		fmt.Printf("Error creating Murabaha chaincode: %v", err)
		return
	}

	if err := chaincode.Start(); err != nil {
		fmt.Printf("Error starting Murabaha chaincode: %v", err)
	}
}