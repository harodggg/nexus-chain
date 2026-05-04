package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/nexus-chain/pkg/api"
	"github.com/nexus-chain/pkg/blockchain"
	"github.com/nexus-chain/pkg/crypto"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime)

	genesisAddr := flag.String("genesis", "", "创世地址（首次运行）")
	port := flag.String("port", ":9876", "API 端口")
	miner := flag.String("miner", "", "矿工地址")
	flag.Parse()

	chainFile := "nexus.chain"
	bc := loadOrCreateChain(chainFile, *genesisAddr)

	if *miner == "" {
		// 如果没指定矿工地址，生成一个
		kp, _ := crypto.GenerateKeyPair()
		*miner = crypto.Address(kp.PublicKey)
		fmt.Printf("🧊 默认矿工地址: %s\n", *miner)
	}

	fmt.Printf("⛓  Nexus Chain v1.0\n")
	fmt.Printf("   Height: %d\n", bc.Height())
	fmt.Printf("   Supply: %.8f NXS\n", float64(bc.TotalSupply)/1e8)
	fmt.Printf("   Blocks: %d\n", len(bc.Blocks))

	srv := api.NewServer(bc, *miner)

	// 保存链到文件
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		saveChain(chainFile, bc)
		os.Exit(0)
	}()

	if err := srv.Start(*port); err != nil {
		log.Fatal(err)
	}
}

func loadOrCreateChain(path, genesisAddr string) *blockchain.Blockchain {
	data, err := os.ReadFile(path)
	if err == nil && len(data) > 0 {
		bc, err := blockchain.Deserialize(data)
		if err == nil && len(bc.Blocks) > 0 {
			fmt.Printf("📂 加载已有链: %d blocks\n", len(bc.Blocks))
			return bc
		}
	}

	if genesisAddr == "" {
		kp, _ := crypto.GenerateKeyPair()
		genesisAddr = crypto.Address(kp.PublicKey)
		fmt.Printf("🔑 生成创世地址: %s\n", genesisAddr)
	}

	bc := blockchain.NewBlockchain(genesisAddr)
	fmt.Printf("🌟 创建新链，创世地址: %s\n", genesisAddr)
	return bc
}

func saveChain(path string, bc *blockchain.Blockchain) {
	data, err := bc.Serialize()
	if err != nil {
		log.Printf("保存链失败: %v", err)
		return
	}
	os.WriteFile(path, data, 0644)
	log.Printf("💾 区块链已保存 (%d bytes)", len(data))
}
