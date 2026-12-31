# Segurança

- Nunca token, senha ou chave no código, no log, na mensagem de commit ou no chat; segredo só em env ou arquivo de segredo.
- Token de terceiro gravado só cifrado (`plataforma/cifra`, tenant como dado associado).
- Log sem dado pessoal: telefone, nome, e-mail e assunto mascarados ou ausentes.
- Autenticação, autorização e validação de entrada conforme o risco; falha de autenticação e de integração externa tratada explicitamente.
- Gitleaks roda em todo `git push` (decisão 041); dependência nova passa pelo `go_vulncheck` e exige justificativa no PR (o que resolve, por que a stdlib não serve).
- Nunca desligar teste, lint, verificação de segurança ou trava de merge para aprovar.
