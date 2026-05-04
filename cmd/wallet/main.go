package main

import (
	"encoding/hex"
	"flag"
	"fmt"

	"github.com/nexus-chain/pkg/crypto"
)

func main() {
	gen := flag.Bool("gen", false, "生成新钱包")
	addr := flag.String("addr", "", "从公钥生成地址")
	pub := flag.String("pub", "", "公钥 hex")
	sign := flag.String("sign", "", "要签名的消息")
	verify := flag.String("verify", "", "要验证的消息")
	sigHex := flag.String("sig", "", "签名 hex")
	flag.Parse()

	if *gen {
		kp, err := crypto.GenerateKeyPair()
		if err != nil {
			panic(err)
		}
		address := crypto.Address(kp.PublicKey)
		fmt.Printf("🔑 新钱包\n")
		fmt.Printf("   地址: %s\n", address)
		fmt.Printf("   公钥: %s\n", hex.EncodeToString(kp.PublicKey))
		fmt.Printf("   私钥: [安全保存]\n")
		return
	}

	if *addr != "" && *pub != "" {
		pubBytes, _ := hex.DecodeString(*pub)
		calcAddr := crypto.Address(pubBytes)
		fmt.Printf("   输入地址: %s\n", *addr)
		fmt.Printf("   计算地址: %s\n", calcAddr)
		fmt.Printf("   匹配: %v\n", calcAddr == *addr)
		return
	}

	if *sign != "" {
		kp, err := crypto.GenerateKeyPair()
		if err != nil {
			panic(err)
		}
		sig, _ := crypto.Sign(kp, []byte(*sign))
		fmt.Printf("   消息: %s\n", *sign)
		fmt.Printf("   公钥: %s\n", hex.EncodeToString(kp.PublicKey))
		fmt.Printf("   签名: %s\n", hex.EncodeToString(sig))
		return
	}

	if *verify != "" && *pub != "" && *sigHex != "" {
		pubBytes, _ := hex.DecodeString(*pub)
		sigBytes, _ := hex.DecodeString(*sigHex)
		ok := crypto.Verify(pubBytes, []byte(*verify), sigBytes)
		fmt.Printf("   验证: %v\n", ok)
		return
	}

	fmt.Println(`用法:
  nexus-wallet -gen                   生成新钱包
  nexus-wallet -addr <addr> -pub <hex> 验证地址
  nexus-wallet -sign "msg"            签名消息
  nexus-wallet -verify "msg" -pub <hex> -sig <hex>  验证签名`)
}
