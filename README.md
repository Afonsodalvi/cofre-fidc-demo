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

## Como testar a skill neste repositório

A auditoria é só leitura: não precisa compilar nem rodar nada.

1. Clone este repositório.
2. Pegue a skill em [Factory-AI/migrate-post-quantum](https://github.com/Factory-AI/migrate-post-quantum) e copie a pasta `skills/migrate-post-quantum` para a pasta de skills do seu agente de código (por exemplo, `.claude/skills/` no Claude Code).
3. Abra o agente na pasta deste repositório e peça: "rode a migrate-post-quantum aqui, só relatório, sem mudar código".
4. Compare com a auditoria de referência, que está no branch [`resultado-da-auditoria`](../../tree/resultado-da-auditoria/auditoria): **7 pontos, 2 graves**. O número pode variar um pouco de uma execução para outra.

O resultado fica num branch separado de propósito: assim o agente audita só o código, sem ler a resposta antes.

Depois, rode a skill no seu próprio projeto. Como ela lê código escrito por outras pessoas, dê a ela só o acesso que a auditoria precisa.
