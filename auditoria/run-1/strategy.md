# Strategy: `cofre-fidc-demo (fictício)`

Escrito a partir da entrevista de configuração de 19/12/2026, respondida pelo dono do repositório. A execução segue este arquivo.

## 1. Escopo (P1: o que verificar?)

| Área | Dentro ou fora | O que tem nela | Notas |
|---|---|---|---|
| Produto | dentro | Código, configuração e dependências de `cofre-fidc-demo` | Resposta: "Só o código e a config do repositório" |
| Build e publicação | fora | | Não escolhido na entrevista |
| Infraestrutura de nuvem | fora | | Não escolhido na entrevista |
| Sistemas corporativos | fora | | Não escolhido na entrevista |
| Fornecedores | fora | | Não escolhido na entrevista |

## 2. Controles de execução (P2)

- Observação ao vivo: desligada (resposta: "Nada além de ler").
- Builds e execuções locais (área G): desligados, só leitura estática.
- Credenciais e conectores: nenhum.

## 3. Tempo de sigilo e prazos (P3)

| Dado | Onde vive ou trafega | Quanto tempo precisa ficar em sigilo |
|---|---|---|
| Dados de KYC dos investidores | Conforme o código mostrar | Não informado na entrevista; registrado como unknown, salvo documento do repositório |
| Transações financeiras | Conforme o código mostrar | Não informado na entrevista; registrado como unknown, salvo documento do repositório |
| Dossiê KYC e transações (projeto fictício) | `docs/retencao-de-dados.md` | 10 anos, conforme a política fictícia do repositório |

- Pedido do dono: verificar o que um atacante conseguiria fazer com esses dados se a criptografia pós-quântica não for adotada.
- Prazos regulatórios: nenhum citado.

## 4. Correção (P4)

- Entrega: só relatório (`audit_only`). Nenhuma PR será aberta.

## Padrões fixos

- Perfil de ameaça: `accelerated`
- Ranking: `default`
- Híbrido primeiro onde houver escolha
- Caminho: `work list`, em sessão única (sem agentes auxiliares)
