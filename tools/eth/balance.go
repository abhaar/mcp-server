package eth

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/params"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const rpcURL = "https://eth.llamarpc.com"

var client *ethclient.Client

func init() {
	c, err := ethclient.Dial(rpcURL)
	if err != nil {
		panic(fmt.Sprintf("failed to connect to Ethereum client: %v", err))
	}
	client = c
}

// GetBalanceInput defines the input params for the GetBalance tool.
type GetBalanceInput struct {
	Address string `json:"address" description:"The address to get the balance for"`
}

// GetBalanceOutput defines the schema for the response of the GetBalance tool.
type GetBalanceOutput struct {
	Address string `json:"address"`
	Balance string `json:"balance"`
}

// GetBalance tool retrieves the Ethereum balance for a given address.
func GetBalance(ctx context.Context, req *mcp.CallToolRequest, input GetBalanceInput) (*mcp.CallToolResult, GetBalanceOutput, error) {
	// Parse the input address. Return an error if the address is invalid.
	address, err := parseAddress(input.Address)
	if err != nil {
		return nil, GetBalanceOutput{}, err
	}

	weis, err := client.BalanceAt(ctx, address, nil)
	if err != nil {
		return nil, GetBalanceOutput{}, fmt.Errorf("failed to get balance: %v", err)
	}

	// Convert wei to eth and format the balance string.
	balanceEth := fmt.Sprintf("%s ETH", convertWeiToEth(weis))
	return nil, GetBalanceOutput{
		Address: input.Address,
		Balance: balanceEth,
	}, nil
}

func parseAddress(address string) (common.Address, error) {
	var zero common.Address
	if !common.IsHexAddress(address) {
		return zero, fmt.Errorf("invalid address: %s", address)
	}

	return common.HexToAddress(address), nil
}

// Convert wei to eth (1 eth = 10^18 wei)
func convertWeiToEth(weiAmount *big.Int) string {
	return new(big.Float).
		Quo(new(big.Float).SetInt(weiAmount), big.NewFloat(params.Ether)).
		Text('f', 6)
}
