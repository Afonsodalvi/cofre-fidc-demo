# cofre-fidc-demo

Serviço **fictício**, criado só para demonstrar uma auditoria pós-quântica em vídeo. Nada aqui roda em produção. Os nomes, parceiros e regras de negócio foram inventados, e o repositório não contém chaves, certificados nem segredos.

O serviço imita um backend de fundo tokenizado:

| Arquivo | O que faz | Criptografia usada de propósito |
|---|---|---|
| `internal/server/tls.go` | API HTTPS pública dos investidores | TLS limitado a grupos clássicos (`X25519`, `P-256`) |
| `go.mod` | Versão de linguagem declarada | `go 1.22`, que mantém a troca de chaves híbrida desligada mesmo compilando com Go 1.24 ou mais novo |
| `internal/kyc/export.go` | Exporta o dossiê KYC do investidor para a gestora parceira | AES-256-GCM com a chave embrulhada em RSA-OAEP 2048 |
| `internal/ledger/signer.go` | Assina as transações das cotas tokenizadas | ECDSA secp256k1 (a mesma curva do Ethereum) |
| `internal/auth/session.go` | Tokens de sessão do painel | JWT RS256 válido por 1 hora |
| `internal/webhook/verify.go` | Confere avisos de liquidação enviados pelo banco liquidante | ECDSA P-256 |
| `docs/retencao-de-dados.md` | Por quanto tempo os dados ficam guardados | Usado pela auditoria para medir o tempo de sigilo |
