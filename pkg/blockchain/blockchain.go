package blockchain

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/nexus-chain/pkg/crypto"
)

// TargetBits PoW 难度（前导零 bit 数）
const TargetBits = 20

// maxNonce 最大 Nonce
const maxNonce = ^uint32(0)

// BlockHeader 区块头
type BlockHeader struct {
	Version       uint32 // 版本
	PrevBlockHash []byte // 前块哈希
	MerkleRoot    []byte // 默克尔根
	Timestamp     int64  // 时间戳
	Bits          uint32 // 难度目标
	Nonce         uint32 // 随机数
}

// Block 区块
type Block struct {
	Header       BlockHeader
	Transactions []*Transaction
	Hash         []byte
}

// Transaction 交易
type Transaction struct {
	Version  uint32
	TxInputs  []TxInput
	TxOutputs []TxOutput
	LockTime  uint32
	Hash      []byte
}

// TxInput 交易输入
type TxInput struct {
	PrevTxHash  []byte // 前一笔交易哈希
	OutputIndex uint32 // 输出索引
	ScriptSig   []byte // 解锁脚本（签名）
	Sequence    uint32
}

// TxOutput 交易输出
type TxOutput struct {
	Value        uint64 // 金额（最小单位：1 = 1e-8 代币）
	ScriptPubKey []byte // 锁定脚本（接收地址）
}

// NewCoinbaseTx 创建 Coinbase 交易（出块奖励）
func NewCoinbaseTx(toAddress string, reward uint64) *Transaction {
	txin := TxInput{
		PrevTxHash:  make([]byte, 32),
		OutputIndex: ^uint32(0),
		ScriptSig:   []byte(fmt.Sprintf("Nexus Block Reward %d", time.Now().Unix())),
		Sequence:    ^uint32(0),
	}
	txout := TxOutput{
		Value:        reward,
		ScriptPubKey: []byte(toAddress),
	}
	tx := &Transaction{
		Version:  1,
		TxInputs:  []TxInput{txin},
		TxOutputs: []TxOutput{txout},
	}
	tx.Hash = tx.CalcHash()
	return tx
}

// NewUTXOTx 创建转账交易（UTXO 模型）
func NewUTXOTx(inputs []TxInput, outputs []TxOutput) *Transaction {
	tx := &Transaction{
		Version:  1,
		TxInputs:  inputs,
		TxOutputs: outputs,
		LockTime:  0,
	}
	tx.Hash = tx.CalcHash()
	return tx
}

// CalcHash 计算交易哈希
func (tx *Transaction) CalcHash() []byte {
	data := tx.Serialize()
	return crypto.Hash256(data)
}

// Serialize 序列化交易
func (tx *Transaction) Serialize() []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, tx.Version)
	binary.Write(&buf, binary.LittleEndian, uint32(len(tx.TxInputs)))
	for _, in := range tx.TxInputs {
		buf.Write(in.PrevTxHash)
		binary.Write(&buf, binary.LittleEndian, in.OutputIndex)
		binary.Write(&buf, binary.LittleEndian, uint32(len(in.ScriptSig)))
		buf.Write(in.ScriptSig)
		binary.Write(&buf, binary.LittleEndian, in.Sequence)
	}
	binary.Write(&buf, binary.LittleEndian, uint32(len(tx.TxOutputs)))
	for _, out := range tx.TxOutputs {
		binary.Write(&buf, binary.LittleEndian, out.Value)
		binary.Write(&buf, binary.LittleEndian, uint32(len(out.ScriptPubKey)))
		buf.Write(out.ScriptPubKey)
	}
	binary.Write(&buf, binary.LittleEndian, tx.LockTime)
	return buf.Bytes()
}

// String 交易字符串
func (tx *Transaction) String() string {
	return fmt.Sprintf("Tx{%s}", hex.EncodeToString(tx.Hash[:8]))
}

// CalculateMerkleRoot 计算交易默克尔根
func CalculateMerkleRoot(txs []*Transaction) []byte {
	if len(txs) == 0 {
		return make([]byte, 32)
	}
	var hashes [][]byte
	for _, tx := range txs {
		hashes = append(hashes, tx.Hash)
	}
	for len(hashes) > 1 {
		if len(hashes)%2 != 0 {
			hashes = append(hashes, hashes[len(hashes)-1])
		}
		var next [][]byte
		for i := 0; i < len(hashes); i += 2 {
			combined := append(hashes[i], hashes[i+1]...)
			next = append(next, crypto.Hash256(combined))
		}
		hashes = next
	}
	return hashes[0]
}

// GenesisBlock 创世区块（自动挖矿）
func GenesisBlock(coinbaseAddr string) *Block {
	cb := NewCoinbaseTx(coinbaseAddr, 50*1e8)
	b := NewBlock([]*Transaction{cb}, nil)
	// 挖创世块
	stop := make(chan struct{})
	b.Mine(stop)
	// 如果 Mine 因 nonce 耗尽而失败，降低难度重试
	for b.Hash == nil {
		target := big.NewInt(1)
		target.Lsh(target, 256-16) // 临时降低难度
		for b.Header.Nonce < ^uint32(0) {
			hash := b.CalculateHash()
			hashInt := new(big.Int).SetBytes(hash)
			if hashInt.Cmp(target) == -1 {
				b.Hash = hash
				break
			}
			b.Header.Nonce++
		}
	}
	return b
}

// NewBlock 创建新区块
func NewBlock(txs []*Transaction, prevHash []byte) *Block {
	header := BlockHeader{
		Version:       1,
		PrevBlockHash: prevHash,
		Timestamp:     time.Now().Unix(),
		Bits:          TargetBits,
	}
	header.MerkleRoot = CalculateMerkleRoot(txs)
	return &Block{
		Header:       header,
		Transactions: txs,
	}
}

// SerializeHeader 序列化区块头（用于挖矿）
func (b *Block) SerializeHeader() []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, b.Header.Version)
	buf.Write(b.Header.PrevBlockHash)
	buf.Write(b.Header.MerkleRoot)
	binary.Write(&buf, binary.LittleEndian, b.Header.Timestamp)
	binary.Write(&buf, binary.LittleEndian, b.Header.Bits)
	binary.Write(&buf, binary.LittleEndian, b.Header.Nonce)
	return buf.Bytes()
}

// CalculateHash 计算区块哈希
func (b *Block) CalculateHash() []byte {
	data := b.SerializeHeader()
	return crypto.Hash256(data)
}

// Mine 挖矿（PoW）
func (b *Block) Mine(stop chan struct{}) {
	target := big.NewInt(1)
	target.Lsh(target, 256-TargetBits)

	b.Hash = nil
	for b.Header.Nonce < maxNonce {
		select {
		case <-stop:
			return
		default:
		}

		hash := b.CalculateHash()
		hashInt := new(big.Int).SetBytes(hash)

		if hashInt.Cmp(target) == -1 {
			b.Hash = hash
			return
		}
		b.Header.Nonce++
	}
}

// ValidatePoW 验证 PoW
func (b *Block) ValidatePoW() bool {
	target := big.NewInt(1)
	target.Lsh(target, 256-TargetBits)
	hashInt := new(big.Int).SetBytes(b.Hash)
	return hashInt.Cmp(target) == -1
}

// String 区块字符串
func (b *Block) String() string {
	return fmt.Sprintf("Block#%s [txs=%d, nonce=%d]",
		hex.EncodeToString(b.Hash[:8]),
		len(b.Transactions),
		b.Header.Nonce)
}

// Blockchain 区块链
type Blockchain struct {
	Blocks      []*Block
	UTXOSet     map[string][]UTXOEntry // address -> UTXOs
	PendingTx   []*Transaction
	Reward      uint64
	TotalSupply uint64
}

// UTXOEntry UTXO 条目
type UTXOEntry struct {
	TxHash      []byte
	OutputIndex uint32
	Value       uint64
	ScriptPubKey []byte
}

// NewBlockchain 创建区块链
func NewBlockchain(coinbaseAddr string) *Blockchain {
	genesis := GenesisBlock(coinbaseAddr)

	bc := &Blockchain{
		Blocks:    []*Block{genesis},
		UTXOSet:   make(map[string][]UTXOEntry),
		Reward:    50 * 1e8, // 50 NXS
	}

	// 初始 UTXO
	bc.indexUTXO(genesis)
	bc.TotalSupply += 50 * 1e8

	return bc
}

// LatestBlock 最新区块
func (bc *Blockchain) LatestBlock() *Block {
	return bc.Blocks[len(bc.Blocks)-1]
}

// Height 区块高度
func (bc *Blockchain) Height() int {
	return len(bc.Blocks) - 1
}

// AddBlock 添加区块
func (bc *Blockchain) AddBlock(b *Block) {
	bc.Blocks = append(bc.Blocks, b)
	bc.indexUTXO(b)
}

// indexUTXO 索引区块中的 UTXO
func (bc *Blockchain) indexUTXO(b *Block) {
	// 消耗输入
	for _, tx := range b.Transactions {
		for _, in := range tx.TxInputs {
			if in.OutputIndex == ^uint32(0) {
				continue // coinbase
			}
			// 从 UTXO 集中移除
			bc.removeUTXO(in.PrevTxHash, in.OutputIndex)
		}
		// 添加输出
		for i, out := range tx.TxOutputs {
			addr := string(out.ScriptPubKey)
			bc.UTXOSet[addr] = append(bc.UTXOSet[addr], UTXOEntry{
				TxHash:       tx.Hash,
				OutputIndex:  uint32(i),
				Value:        out.Value,
				ScriptPubKey: out.ScriptPubKey,
			})
		}
	}
}

// removeUTXO 移除 UTXO
func (bc *Blockchain) removeUTXO(txHash []byte, index uint32) {
	for addr, entries := range bc.UTXOSet {
		var kept []UTXOEntry
		for _, e := range entries {
			if !bytes.Equal(e.TxHash, txHash) || e.OutputIndex != index {
				kept = append(kept, e)
			}
		}
		bc.UTXOSet[addr] = kept
	}
}

// GetBalance 获取地址余额
func (bc *Blockchain) GetBalance(addr string) uint64 {
	var total uint64
	for _, e := range bc.UTXOSet[addr] {
		total += e.Value
	}
	return total
}

// CreateSendTx 创建转账交易
func (bc *Blockchain) CreateSendTx(fromAddr string, toAddr string, amount uint64, sign func([]byte) []byte) *Transaction {
	var inputs []TxInput
	var totalInput uint64

	// 收集足够的 UTXO
	for _, e := range bc.UTXOSet[fromAddr] {
		inputs = append(inputs, TxInput{
			PrevTxHash:  e.TxHash,
			OutputIndex: e.OutputIndex,
			Sequence:    ^uint32(0),
		})
		totalInput += e.Value
		if totalInput >= amount {
			break
		}
	}

	outputs := []TxOutput{
		{Value: amount, ScriptPubKey: []byte(toAddr)},
	}

	// 找零
	if change := totalInput - amount; change > 0 {
		outputs = append(outputs, TxOutput{Value: change, ScriptPubKey: []byte(fromAddr)})
	}

	tx := NewUTXOTx(inputs, outputs)

	// 签名所有输入
	msg := tx.Serialize()
	for i := range tx.TxInputs {
		tx.TxInputs[i].ScriptSig = append([]byte(fromAddr+":"), sign(msg)...)
	}

	return tx
}

// PrintChain 打印区块链
func (bc *Blockchain) PrintChain() {
	fmt.Println(strings.Repeat("═", 60))
	fmt.Printf("Nexus Chain - Height: %d\n", bc.Height())
	fmt.Printf("Total Supply: %.8f NXS\n", float64(bc.TotalSupply)/1e8)
	fmt.Println(strings.Repeat("═", 60))

	for i, b := range bc.Blocks {
		fmt.Printf("\nBlock #%d\n", i)
		fmt.Printf("  Hash:     %s\n", hex.EncodeToString(b.Hash))
		fmt.Printf("  Previous: %s\n", hex.EncodeToString(b.Header.PrevBlockHash))
		fmt.Printf("  Time:     %s\n", time.Unix(b.Header.Timestamp, 0).Format(time.RFC3339))
		fmt.Printf("  Nonce:    %d\n", b.Header.Nonce)
		fmt.Printf("  Txs:      %d\n", len(b.Transactions))
		fmt.Printf("  Valid PoW: %v\n", b.ValidatePoW())

		for _, tx := range b.Transactions {
			fmt.Printf("  ├─ %s\n", tx.String())
			for i, out := range tx.TxOutputs {
				fmt.Printf("  │  out[%d]: %.8f NXS → %s\n",
					i, float64(out.Value)/1e8, string(out.ScriptPubKey))
			}
		}
	}
}
