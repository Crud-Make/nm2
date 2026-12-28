# Pendências técnicas

Trabalho técnico que o Thiago mandou registrar para depois, com a prioridade dele. Cada item vira spec própria quando
for feito.

| # | Pendência | Prioridade | Origem | O que se sabe |
|---|---|---|---|---|
| 1 | Rotação da `CHAVE_CIFRA` | **Prioritária** | Thiago, 20/12/2026 (spec 094) | `plataforma/cifra` é AES-256-GCM com uma chave só, sem identificador de versão no dado cifrado (`cifra.go:19-53`); `Decifrar` falha com outra chave. A decisão 013:16 deixa a chave fora da central de chaves. Trocar a env hoje quebra todos os segredos e arquivos cifrados (tokens de canais, Drive, Outlook, Gmail, ligações, pautas, original histórico da 094). Caminho provável: versão da chave no formato ou na linha, recifragem em lote com as duas chaves carregadas. Até lá: **não trocar a chave atual**. |
