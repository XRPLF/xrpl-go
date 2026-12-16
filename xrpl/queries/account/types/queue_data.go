//revive:disable:var-naming
package types

import "github.com/XRPLF/xrpl-go/xrpl/transaction/types"

// QueueData describes queued transactions for one account. SequenceCount
// and TicketCount separate the nonce types. A nil AuthChangeQueued or
// MaxSpendDropsTotal means the server omitted the field.
type QueueData struct {
	TxnCount           uint64                   `json:"txn_count"`
	SequenceCount      uint32                   `json:"sequence_count,omitempty"`
	TicketCount        uint32                   `json:"ticket_count,omitempty"`
	AuthChangeQueued   *bool                    `json:"auth_change_queued,omitempty"`
	LowestSequence     uint64                   `json:"lowest_sequence,omitempty"`
	HighestSequence    uint64                   `json:"highest_sequence,omitempty"`
	LowestTicket       uint32                   `json:"lowest_ticket,omitempty"`
	HighestTicket      uint32                   `json:"highest_ticket,omitempty"`
	MaxSpendDropsTotal *types.XRPCurrencyAmount `json:"max_spend_drops_total,omitempty"`
	Transactions       []QueueTransaction       `json:"transactions,omitempty"`
}
