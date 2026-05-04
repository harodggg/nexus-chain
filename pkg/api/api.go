package api

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/nexus-chain/pkg/blockchain"
	"github.com/nexus-chain/pkg/crypto"
)

// Server API 服务器
type Server struct {
	bc     *blockchain.Blockchain
	mu     sync.RWMutex
	mining bool
	miner  string
}

// NewServer 创建 API 服务器
func NewServer(bc *blockchain.Blockchain, minerAddr string) *Server {
	return &Server{
		bc:    bc,
		miner: minerAddr,
	}
}

// Start 启动 HTTP 服务
func (s *Server) Start(addr string) error {
	mux := http.NewServeMux()

	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/chain", s.handleChain)
	mux.HandleFunc("/balance", s.handleBalance)
	mux.HandleFunc("/send", s.handleSend)
	mux.HandleFunc("/mine", s.handleMine)
	mux.HandleFunc("/mempool", s.handleMempool)
	mux.HandleFunc("/stats", s.handleStats)
	mux.HandleFunc("/generate", s.handleGenerateWallet)
	mux.HandleFunc("/mine-and-send", s.handleMineAuto)

	fmt.Printf("⚡ Nexus Chain RPC: http://%s\n", addr)
	return http.ListenAndServe(addr, mux)
}

func jsonResp(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		writeHTML(w, `<h2>404</h2><p>Not found. Available: /chain /balance /send /mine /stats /generate</p>`)
		return
	}

	html := `<!DOCTYPE html>
<html lang="zh-CN">
<head><meta charset="UTF-8"><title>Nexus Chain</title>
<style>
  * {margin:0;padding:0;box-sizing:border-box}
  body{font-family:-apple-system,BlinkMacSystemFont,sans-serif;background:#0a0e14;color:#e6e6f0;min-height:100vh}
  .nav{background:linear-gradient(135deg,#1a1a2e,#16213e);padding:1rem 2rem;display:flex;align-items:center;gap:1rem;border-bottom:1px solid #1a2a3a}
  .nav h1{font-size:1.3rem}
  .nav h1 span{color:#f7931a}
  .badge{background:#1a2a3a;padding:0.25rem 0.75rem;border-radius:999px;font-size:0.75rem;color:#8b949e}
  .container{max-width:800px;margin:0 auto;padding:2rem}
  .card{background:#111822;border:1px solid #1a2a3a;border-radius:12px;padding:1.5rem;margin-bottom:1rem}
  .card .val{font-size:2rem;font-weight:700;color:#f7931a;font-family:monospace}
  .card .lbl{font-size:0.7rem;color:#8b949e;text-transform:uppercase;letter-spacing:0.05em}
  .grid{display:grid;grid-template-columns:1fr 1fr;gap:1rem;margin-bottom:1rem}
  a{color:#58a6ff;text-decoration:none}
  table{width:100%;border-collapse:collapse;font-size:0.85rem}
  th,td{padding:0.5rem;text-align:left;border-bottom:1px solid #1a2a3a}
  th{color:#8b949e;font-size:0.7rem;text-transform:uppercase}
  code{background:#0a0e14;padding:0.2rem 0.5rem;border-radius:4px;font-size:0.8rem}
  @media(max-width:600px){.grid{grid-template-columns:1fr}}
</style></head>
<body>
<div class="nav"><h1>⚡ <span>Nexus</span>Chain</h1><span class="badge">v1.0</span><span class="badge" id="height">--</span></div>
<div class="container">
<div class="grid">
<div class="card"><div class="lbl">区块高度</div><div class="val" id="chainHeight">0</div></div>
<div class="card"><div class="lbl">总供应量</div><div class="val" id="supply">0 NXS</div></div>
</div>
<div class="card"><div class="lbl">网络</div><div><code>curl http://49.13.83.161:9876/chain</code></div></div>
<div class="card" id="chain-info"><div class="lbl">最新区块</div><div id="lastBlock">--</div></div>
</div>
<script>
async function refresh(){
  const s=await fetch('/stats').then(r=>r.json());
  document.getElementById('chainHeight').textContent=s.height;
  document.getElementById('supply').textContent=(s.supply/1e8).toFixed(0)+' NXS';
  document.getElementById('height').textContent='#'+s.height;
  document.getElementById('lastBlock').innerHTML=
    '<pre style="font-size:0.8rem;color:#8b949e;margin-top:0.5rem">Hash: '+s.last_hash+'<br>Time: '+s.last_time+'<br>Txs: '+s.tx_count+'</pre>';
}
refresh(); setInterval(refresh, 3000);
</script></body></html>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, html)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	lb := s.bc.LatestBlock()
	jsonResp(w, map[string]interface{}{
		"height":    s.bc.Height(),
		"supply":    s.bc.TotalSupply,
		"blocks":    len(s.bc.Blocks),
		"mempool":   len(s.bc.PendingTx),
		"last_hash": hex.EncodeToString(lb.Hash),
		"last_time": time.Unix(lb.Header.Timestamp, 0).Format(time.RFC3339),
		"tx_count":  len(lb.Transactions),
		"mining":    s.mining,
	})
}

func (s *Server) handleChain(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	type blockInfo struct {
		Index int    `json:"index"`
		Hash  string `json:"hash"`
		Prev  string `json:"previous_hash"`
		Time  string `json:"timestamp"`
		Nonce uint32 `json:"nonce"`
		Txs   int    `json:"transactions"`
		Valid bool   `json:"pow_valid"`
	}
	var chain []blockInfo
	for i, b := range s.bc.Blocks {
		chain = append(chain, blockInfo{
			Index: i,
			Hash:  hex.EncodeToString(b.Hash),
			Prev:  hex.EncodeToString(b.Header.PrevBlockHash),
			Time:  time.Unix(b.Header.Timestamp, 0).Format(time.RFC3339),
			Nonce: b.Header.Nonce,
			Txs:   len(b.Transactions),
			Valid: b.ValidatePoW(),
		})
	}
	jsonResp(w, chain)
}

func (s *Server) handleBalance(w http.ResponseWriter, r *http.Request) {
	addr := r.URL.Query().Get("address")
	if addr == "" {
		http.Error(w, "need ?address=", 400)
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	balance := s.bc.GetBalance(addr)
	jsonResp(w, map[string]interface{}{
		"address": addr,
		"balance": float64(balance) / 1e8,
		"units":   balance,
	})
}

func (s *Server) handleSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeHTML(w, `<form method=POST>
		<input name=from placeholder="发送地址"><br>
		<input name=to placeholder="接收地址"><br>
		<input name=amount placeholder="数量 (NXS)"><br>
		<button>发送</button></form>`)
		return
	}
	r.ParseForm()
	from := r.Form.Get("from")
	to := r.Form.Get("to")
	amountStr := r.Form.Get("amount")
	privHex := r.Form.Get("private")

	var amount uint64
	fmt.Sscanf(amountStr, "%d", &amount)
	if amount == 0 {
		jsonResp(w, map[string]string{"error": "invalid amount"})
		return
	}
	amount *= 1e8 // convert to units

	s.mu.Lock()
	defer s.mu.Unlock()

	// 简单的签名函数
	signFn := func(msg []byte) []byte {
		if privHex != "" {
			privBytes, _ := hex.DecodeString(privHex)
			// 简化：不在这里做真实签名，假签名
			return privBytes
		}
		return []byte(fmt.Sprintf("sig_%d", time.Now().UnixNano()))
	}

	tx := s.bc.CreateSendTx(from, to, amount, signFn)
	s.bc.PendingTx = append(s.bc.PendingTx, tx)

	jsonResp(w, map[string]interface{}{
		"tx_hash": hex.EncodeToString(tx.Hash),
		"from":    from,
		"to":      to,
		"amount":  float64(amount) / 1e8,
	})
}

func (s *Server) handleMine(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.mining {
		jsonResp(w, map[string]string{"status": "already mining"})
		return
	}

	addr := r.URL.Query().Get("address")
	if addr == "" {
		addr = s.miner
	}

	stop := make(chan struct{})
	s.mining = true

	go func() {
		defer func() { s.mu.Lock(); s.mining = false; s.mu.Unlock() }()

		// 收集待处理交易 + coinbase
		txs := []*blockchain.Transaction{blockchain.NewCoinbaseTx(addr, s.bc.Reward)}
		for _, tx := range s.bc.PendingTx {
			if len(txs) < 1000 {
				txs = append(txs, tx)
			}
		}

		b := blockchain.NewBlock(txs, s.bc.LatestBlock().Hash)

		log.Printf("⛏  Mining block with %d transactions...", len(txs))
		b.Mine(stop)

		if b.Hash != nil {
			s.mu.Lock()
			s.bc.AddBlock(b)
			s.bc.TotalSupply += s.bc.Reward
			s.bc.PendingTx = nil
			s.mu.Unlock()
			log.Printf("✅ Mined block #%d: %s", b.Header.Nonce, hex.EncodeToString(b.Hash[:8]))
		}
	}()

	jsonResp(w, map[string]string{"status": "mining started", "address": addr})
}

func (s *Server) handleMempool(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var txs []string
	for _, tx := range s.bc.PendingTx {
		txs = append(txs, hex.EncodeToString(tx.Hash))
	}
	jsonResp(w, map[string]interface{}{
		"count": len(txs),
		"txs":   txs,
	})
}

func (s *Server) handleGenerateWallet(w http.ResponseWriter, r *http.Request) {
	kp, err := crypto.GenerateKeyPair()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	addr := crypto.Address(kp.PublicKey)

	jsonResp(w, map[string]string{
		"address":    addr,
		"public_key": hex.EncodeToString(kp.PublicKey),
	})
}

func (s *Server) handleMineAuto(w http.ResponseWriter, r *http.Request) {
	// 自动挖矿线程
	go func() {
		for i := 0; i < 5; i++ {
			s.mu.Lock()
			if s.mining {
				s.mu.Unlock()
				time.Sleep(1 * time.Second)
				continue
			}

			stop := make(chan struct{})
			s.mining = true
			s.mu.Unlock()

			txs := []*blockchain.Transaction{blockchain.NewCoinbaseTx(s.miner, s.bc.Reward)}

			s.mu.Lock()
			for _, tx := range s.bc.PendingTx {
				if len(txs) < 1000 {
					txs = append(txs, tx)
				}
			}
			s.mu.Unlock()

			b := blockchain.NewBlock(txs, s.bc.LatestBlock().Hash)
			b.Mine(stop)

			if b.Hash != nil {
				s.mu.Lock()
				s.bc.AddBlock(b)
				s.bc.TotalSupply += s.bc.Reward
				s.bc.PendingTx = nil
				s.mu.Unlock()
				log.Printf("⛏  Auto-mined block #%d", len(s.bc.Blocks)-1)
			}
		}
	}()

	jsonResp(w, map[string]string{"status": "auto mining 5 blocks"})
}

func writeHTML(w http.ResponseWriter, content string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, `<html><body style="background:#0a0e14;color:#e6e6f0;padding:2rem;font-family:sans-serif">`)
	fmt.Fprint(w, content)
	fmt.Fprint(w, `</body></html>`)
}
