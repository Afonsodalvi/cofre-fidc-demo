# Auditoria de referência

Resultado da skill [migrate-post-quantum](https://github.com/Factory-AI/migrate-post-quantum) (commit `167a601`) rodada uma vez neste repositório, no commit `49aea22`, em 19/12/2026. Modo: só leitura, só relatório.

**Resultado:** 7 pontos. 2 graves, 2 médios, 2 baixos e 1 que precisa de validação.

| Arquivo | O que tem |
|---|---|
| [`run-1/REPORT.md`](run-1/REPORT.md) | O relatório para ler, com os pontos em ordem de gravidade e o plano de migração |
| [`run-1/findings.json`](run-1/findings.json) | Um registro por ponto encontrado: algoritmo, onde aparece, gravidade e como migrar |
| [`run-1/cbom.json`](run-1/cbom.json) | Inventário da criptografia no formato CycloneDX 1.6 (CBOM) |
| [`run-1/coverage-ledger.json`](run-1/coverage-ledger.json) | O que foi verificado e o que ficou de fora |
| [`run-1/strategy.md`](run-1/strategy.md) | As respostas da entrevista inicial e o escopo da auditoria |
| [`run-1/run-metadata.json`](run-1/run-metadata.json) | Como a auditoria foi rodada |
| [`run-1/units/`](run-1/units/) | Saída bruta do scanner (locais candidatos, antes da análise) |
