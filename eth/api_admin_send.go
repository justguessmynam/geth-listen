package eth

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/log"
)

// TxSendResult is the outcome of pushing one transaction to the chosen peer.
type TxSendResult struct {
	Hash   common.Hash `json:"hash"`
	SentAt string      `json:"sentAt"`
	Error  string      `json:"error,omitempty"`
}

// PushTransactions writes the given raw transactions straight to one connected
// peer as eth Transactions messages. It bypasses the local transaction pool and
// the local broadcast logic, so the chosen peer is the only entry point.
func (api *AdminAPI) PushTransactions(peerID string, rawTxs []hexutil.Bytes, intervalMs uint64) ([]TxSendResult, error) {
	if len(rawTxs) == 0 {
		return nil, errors.New("no transactions given")
	}
	txs := make([]*types.Transaction, len(rawTxs))
	for i, raw := range rawTxs {
		tx := new(types.Transaction)
		if err := tx.UnmarshalBinary(raw); err != nil {
			return nil, fmt.Errorf("transaction %d: %w", i, err)
		}
		if tx.Type() == types.BlobTxType {
			return nil, fmt.Errorf("transaction %d: blob transactions cannot be pushed directly", i)
		}
		txs[i] = tx
	}
	peer := api.eth.handler.peers.peer(peerID)
	if peer == nil {
		return nil, fmt.Errorf("peer %s not connected", peerID)
	}
	logFile, err := os.OpenFile(api.eth.txSendLogPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return nil, fmt.Errorf("open send log: %w", err)
	}
	defer logFile.Close()
	logger := log.NewLogger(log.JSONHandler(logFile))

	results := make([]TxSendResult, len(txs))
	for i, tx := range txs {
		sentAt := time.Now()
		sendErr := peer.SendTransactions(types.Transactions{tx})
		results[i] = TxSendResult{Hash: tx.Hash(), SentAt: sentAt.Format(time.RFC3339Nano)}
		if sendErr != nil {
			results[i].Error = sendErr.Error()
		}
		logger.Info("tx_sent",
			"timestamp", results[i].SentAt,
			"tx_hash", tx.Hash(),
			"peer_id", peer.ID(),
			"peer_ip", peer.Node().IP().String(),
			"error", results[i].Error,
		)
		if sendErr != nil {
			break
		}
		if intervalMs > 0 && i < len(txs)-1 {
			time.Sleep(time.Duration(intervalMs) * time.Millisecond)
		}
	}
	return results, nil
}
