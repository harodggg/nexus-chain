package blockchain

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
)

// Serialize 序列化区块链
func (bc *Blockchain) Serialize() ([]byte, error) {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	if err := enc.Encode(bc.Blocks); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Deserialize 反序列化区块链
func Deserialize(data []byte) (*Blockchain, error) {
	var blocks []*Block
	buf := bytes.NewReader(data)
	dec := gob.NewDecoder(buf)
	if err := dec.Decode(&blocks); err != nil {
		return nil, err
	}
	return &Blockchain{
		Blocks:      blocks,
		UTXOSet:     make(map[string][]UTXOEntry),
		TotalSupply: uint64(len(blocks)-1) * 50 * 1e8,
	}, nil
}

// 注册 gob 类型
func init() {
	gob.Register(&Block{})
	gob.Register(&Transaction{})
}

// SerializeBlock 序列化单个区块
func (b *Block) SerializeBlock() ([]byte, error) {
	var buf bytes.Buffer
	if err := binary.Write(&buf, binary.LittleEndian, uint32(len(b.Transactions))); err != nil {
		return nil, err
	}
	header := b.SerializeHeader()
	binary.Write(&buf, binary.LittleEndian, uint32(len(header)))
	buf.Write(header)
	binary.Write(&buf, binary.LittleEndian, uint32(len(b.Hash)))
	buf.Write(b.Hash)
	for _, tx := range b.Transactions {
		txData := tx.Serialize()
		binary.Write(&buf, binary.LittleEndian, uint32(len(txData)))
		buf.Write(txData)
	}
	return buf.Bytes(), nil
}
