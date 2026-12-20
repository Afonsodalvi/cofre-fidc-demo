**Confidencial.** Este relatório mostra onde a criptografia é mais fraca. Compartilhe só com quem precisa.

# Auditoria de criptografia pós-quântica: `cofre-fidc-demo (fictício)`

Feita com a skill `migrate-post-quantum` (Factory AI, commit `167a601`), execução `run-1`, 19/12/2026. Status: completa dentro do escopo escolhido. Cobertura: parcial, porque só o produto estava no escopo.

## 1. Resumo da execução

| | |
|---|---|
| Escopo | Repositório fictício `cofre-fidc-demo`, commit 49aea22 |
| Caminho | Work list em sessão única; todos os arquivos lidos por inteiro |
| Perfil de ameaça | `accelerated` |
| Início | Entrevista (`strategy.md`) |
| Observação ao vivo | Desligada |
| Suposições | Tempo de sigilo tirado de `docs/retencao-de-dados.md` (10 anos) |
| Verificação | Gap pass do próprio líder |
| Como os fatos foram estabelecidos | 0 ao vivo, 6 só código, 0 declarados, 1 sem confirmação |

## 2. Postura

Nada está protegido contra o computador quântico. Dois achados são graves porque protegem dados de longa duração no caminho padrão: o dossiê KYC vai para o bucket da gestora trancado só com RSA-OAEP e fica lá por 10 anos, e a API dos investidores fixa uma lista de grupos clássicos que impede o híbrido. Mesmo removendo essa lista, o `go.mod` em `go 1.22` manteria o híbrido desligado. A chave que emite as cotas é uma só para todas as séries; o risco dela é falsificação no futuro, não leitura de dados.

## 3. Contagem

| Área | Alta | Média | Baixa | Informativa | Precisa validar |
|---|---|---|---|---|---|
| Produto | 2 | 2 | 2 | 0 | 1 |
| Build e publicação | fora do escopo | | | | |
| Infraestrutura de nuvem | fora do escopo | | | | |
| Sistemas corporativos | fora do escopo | | | | |
| Fornecedores | fora do escopo | | | | |

Registros confirmados: 6, todos "só código" (lidos no código, não confirmados no sistema rodando).

## 4. Achados

Ordenados por faixa; dentro da faixa, ligado por padrão antes de opcional, e sigilo antes de assinatura.

| # | Severidade | Achado | Onde | Função | Tamanho | Evidência | Alcance | Controle | Caminho |
|---|---|---|---|---|---|---|---|---|---|
| 1 | Alta | Dossiê KYC exportado para a gestora é protegido só por RSA-OAEP | `internal/kyc/export.go`:36 + 2 | Cifra com chave pública | 2048 | Só código | single system | Nosso código | Somar pós-quântico ao clássico |
| 2 | Alta | API dos investidores aceita só troca de chaves clássica | `internal/server/tls.go`:20 + 1 | Troca de chaves | 256 | Só código | single system | Nosso código | Ligar híbrido |
| 3 | Média | Uma única chave secp256k1 emite e queima as cotas de todas as séries | `internal/ledger/signer.go`:14 + 2 | Assinatura | 256 | Só código | multiple systems | Nosso código | Esperar o ecossistema |
| 4 | Média | Avisos de liquidação do banco são aceitos com assinatura ECDSA P-256 | `internal/webhook/verify.go`:11 + 1 | Assinatura | 256 | Só código | single system | Fornecedor | Pedir ao fornecedor |
| 5 | Baixa | go.mod em 1.22 mantém o híbrido desligado mesmo com Go novo | `go.mod`:3 + 1 | Troca de chaves | 256 | Só código | single system | Configuração | Mudar configuração |
| 6 | Baixa | Tokens de sessão do painel são assinados com RS256 | `internal/auth/session.go`:17 + 1 | Assinatura | não aparece | Só código | single system | Nosso código | Somar pós-quântico ao clássico |

## 5. Principais achados em detalhe

### Dossiê KYC exportado para a gestora é protegido só por RSA-OAEP (Alta)

- Fingerprint: `repo:cofre-fidc-demo:public-key-encryption:RSA-OAEP-2048:internal/kyc/export.go`
- O que é: RSA-OAEP with SHA-256 wrapping an AES-256-GCM key; cifra com chave pública.
- Evidência (só código): `internal/kyc/export.go`:36 (Accepts the manager key only if it is RSA with at least 2048 bits); `internal/kyc/export.go`:63 (rsa.EncryptOAEP wraps the per-file AES key); `docs/retencao-de-dados.md`:3 (KYC dossiers are kept for 10 years after the relationship ends)
- O que protege: SealForManager cifra o dossiê KYC com AES-256-GCM e embrulha a chave AES com a chave pública RSA da gestora (RSA-OAEP, SHA-256). O job noturno envia o arquivo ao bucket da gestora, onde ele fica guardado. Quem copiar o arquivo e um dia quebrar RSA recupera a chave AES e lê documento, CPF e renda do investidor.
- Por que esta severidade: Classical-only public-key encryption protecting the product's stored data in the default configuration (nightly export).
- Migração: ML-KEM-768 (FIPS 203) through a standard envelope format that the manager's library defines, for example HPKE with an ML-KEM or hybrid KEM it names. Passos: Agree with the fund manager on a standard envelope format with an ML-KEM or hybrid KEM that both libraries implement → Publish the manager's new public key next to the RSA key and teach the reader side to open both formats first → Switch the nightly job to the new format, then retire the RSA wrapping in a later change → Decide with the manager whether files already stored should be re-encrypted
- Bloqueios: The fund manager must support the new format before the producer switches

### API dos investidores aceita só troca de chaves clássica (Alta)

- Fingerprint: `repo:cofre-fidc-demo:key-exchange:tls-classical-groups:internal/server/tls.go`
- O que é: TLS key exchange limited to X25519 and ECDHE P-256; troca de chaves.
- Evidência (só código): `internal/server/tls.go`:20 (CurvePreferences lists only tls.X25519 and tls.CurveP256); `internal/server/tls.go`:18 (MinVersion is TLS 1.2, where the hybrid groups do not exist)
- O que protege: NewInvestorAPI fixa CurvePreferences em X25519 e P-256 e aceita TLS 1.2. Com essa lista, o servidor nunca negocia X25519MLKEM768, mesmo compilado com um Go que suporta o híbrido. Quem gravar o tráfego dos investidores hoje pode decifrá-lo quando a troca clássica cair.
- Por que esta severidade: Classical-only key exchange protecting the product's main traffic in the default configuration.
- Migração: X25519MLKEM768 (TLS 1.3 hybrid group, built into Go 1.24 and later). Passos: Remove the fixed CurvePreferences list, or put tls.X25519MLKEM768 first in it → Raise the go line in go.mod to 1.24 or later so the runtime default keeps the hybrid on (see the related record) → Require TLS 1.3 for clients that support it and keep TLS 1.2 only for partners that need it, recorded as an exception → Check with one handshake from a Go 1.24+ client that the negotiated group is X25519MLKEM768

### Uma única chave secp256k1 emite e queima as cotas de todas as séries (Média)

- Fingerprint: `repo:cofre-fidc-demo:signature:ECDSA-secp256k1:internal/ledger/signer.go`
- O que é: ECDSA secp256k1 (Ethereum transaction signature); assinatura.
- Evidência (só código): `internal/ledger/signer.go`:14 (The same issuer key holds the MINTER role in every series contract); `internal/ledger/signer.go`:26 (crypto.HexToECDSA loads the key from ISSUER_PRIVATE_KEY); `internal/ledger/signer.go`:35 (types.SignTx signs every quota transaction with it)
- O que protege: LoadIssuer lê a chave do emissor (secp256k1) de uma variável de ambiente e assina mint, burn e transferências. O comentário do código diz que a mesma chave tem o papel MINTER em todos os contratos de série. A chave pública fica visível na blockchain desde a primeira transação.
- Por que esta severidade: Signing key that relying parties trust for years and that can be rotated in place by granting the role to a new address.
- Migração: A post-quantum signature (ML-DSA or SLH-DSA) once the chain or a smart-account standard can verify it. Passos: Give each series its own issuer key so a forged signature opens one contract, not all → Keep the key in a KMS or HSM behind a signer interface, so the algorithm can change in one place → Prepare the role rotation procedure (grant to a new address, revoke the old one) and test it → Track Ethereum account-abstraction work that can verify a post-quantum signature, and move the MINTER role to such an account when it exists
- Bloqueios: Ethereum transactions only accept secp256k1 signatures today

### Avisos de liquidação do banco são aceitos com assinatura ECDSA P-256 (Média)

- Fingerprint: `repo:cofre-fidc-demo:signature:ECDSA-P256:internal/webhook/verify.go`
- O que é: ECDSA P-256 with SHA-256 (ASN.1 signature); assinatura.
- Evidência (só código): `internal/webhook/verify.go`:11 (The bank's public key was exchanged once at onboarding and is pinned); `internal/webhook/verify.go`:19 (ecdsa.VerifyASN1 decides whether the notice is accepted)
- O que protege: VerifySettlement aceita um aviso de liquidação quando a assinatura ECDSA P-256 do banco confere com a chave fixada na configuração. Quem forjar essa assinatura consegue marcar uma liquidação que não aconteceu.
- Por que esta severidade: A third party's signing key in a trust path that must stay trusted for years.
- Migração: ML-DSA-65 (FIPS 204) signatures on settlement notices. Passos: Ask the settlement bank for its post-quantum signing plan and date → Accept both signatures during the transition, then refuse ECDSA-only notices
- Bloqueios: Only the bank can change its signing key

### go.mod em 1.22 mantém o híbrido desligado mesmo com Go novo (Baixa)

- Fingerprint: `repo:cofre-fidc-demo:key-exchange:go-directive-1.22:go.mod`
- O que é: Go runtime TLS default groups without X25519MLKEM768; troca de chaves.
- Evidência (só código): `go.mod`:3 (go 1.22); `https://go.dev/doc/godebug` (An older go line keeps that version's defaults; X25519MLKEM768 became the default in Go 1.24 and the tlsmlkem setting reverts it)
- O que protege: A linha go 1.22 faz o Go 1.24 ou mais novo usar os padrões antigos, e o padrão antigo de tlsmlkem é desligado. Qualquer conexão TLS que não fixe grupos próprios fica sem X25519MLKEM768. Hoje isso só não pesa mais porque o servidor já fixa uma lista clássica (registro relacionado).
- Por que esta severidade: A setting value that removes a hybrid from the runtime default.
- Migração: X25519MLKEM768 through the Go runtime default. Passos: Raise the go line to 1.24 or later in its own change and run the test suite → Confirm with a handshake that the negotiated group is X25519MLKEM768


## 6. Já híbrido ou pós-quântico

Nenhum.

## 7. Precisa validar

1. **O algoritmo do certificado da API não aparece no repositório.** Falta: The certificate is not in the repository. Como conferir: Run openssl x509 -noout -text on the deployed certificate and record the key type and signature algorithm / Record who issues it and how often it is renewed.

## 8. Cobertura

`deps/go`: partial · `repo/cofre-fidc-demo`: covered · `system/build-and-release`: out_of_scope · `system/cloud-infrastructure`: out_of_scope · `system/corporate-systems`: out_of_scope · `vendor/all`: out_of_scope

- `repo/cofre-fidc-demo` coberto: os 9 arquivos foram lidos por inteiro.
- `deps/go` parcial: sem `go.sum`, as versões resolvidas não foram lidas.

Criptografia simétrica e hashes ficaram fora do escopo, como manda o caminho padrão da skill.

## 9. Limites

- O que foi lido no repositório pode ser diferente do que roda em produção. Nada aqui foi observado ao vivo.
- O alcance (quem confia em cada chave) lista só o que esta auditoria conseguiu ver.
- O scanner e a leitura podem deixar passar usos escolhidos por padrões de bibliotecas ou configuração gerada.
- Suporte de padrões e produtos muda rápido; afirmações sobre versões valem para a data citada.


## 10. Próximo passo

Nada foi alterado. A entrevista definiu "só relatório", então nenhuma PR será aberta.
