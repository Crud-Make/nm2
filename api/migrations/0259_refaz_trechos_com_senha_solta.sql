-- Spec 115, item 18. Dono: conhecimento. O corte 7 é o da máscara que pega também a senha sem dois-pontos ou sozinha na linha e a chave de
-- serviço sem rótulo. Só a fonte com trecho suspeito fica no 6, e o conhecimento.refragmentar a refaz do original ao subir, sem vetor novo se
-- nada mudar; as outras passam ao 7 sem reler. O PDF lido por inteiro também passa: a tabela em imagem dele já foi lida.

-- +goose Up
UPDATE versoes_conhecimento v SET fragmentador = CASE WHEN v.fragmentador < 0 THEN -7 ELSE 7 END
WHERE abs(v.fragmentador) = 6
  AND NOT EXISTS (
      SELECT 1 FROM trechos_conhecimento t
      JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id
      WHERE t.tenant_id = v.tenant_id AND t.versao_id = v.id
        AND t.conteudo ~ ANY (ARRAY[
            -- já mascarado: a palavra apagada à toa pode voltar
            '\[(CREDENCIAL_REMOVIDA|protegida)\]',
            -- rótulo de credencial com número logo adiante, na mesma linha ou na de baixo
            '(?i)\y(senhas?|password|passwd|pwd|pass|passcode|passkey|passphrase|pin|token|chave|2fa|otp|c[oó]digo de (acesso|verifica\w*|seguran\w*))\y.{0,80}[0-9]',
            -- palavra com símbolo de senha no meio ou no fim
            '(^|[^A-Za-z0-9_@./:=?&%-])[A-Za-z0-9]+[@#$!][A-Za-z0-9@#$!]*[0-9]|[A-Za-z]{2}[0-9]+[@#$]',
            -- sem rótulo, ao lado do login: "Meu INSS: X" e CPF seguido de X
            '(?i)\y(meu\s+inss|gov\.?br)\s*[:=–-]\s*\S*[0-9]|[0-9]{3}\.[0-9]{3}\.[0-9]{3}-[0-9]{2}\s*[/|–-]?\s*[a-z]+[0-9]',
            -- sozinha na linha, como num comentário do ClickUp
            '\n[ \t>*_-]*[A-Za-z]+[0-9]{3,}\.?\s*(\n|$)',
            -- chave de serviço ou senha dentro de um endereço
            'sk-[A-Za-z0-9_-]{16}|AIza[0-9A-Za-z_-]{20}|EAA[A-Za-z0-9]{40}|gh[pousr]_|github_pat_|(AKIA|ASIA)[0-9A-Z]{16}|pk_[0-9]+_|[spr]k_(live|test)_',
            'glpat-|xox[abprs]-|eyJ[A-Za-z0-9_-]+\.|PRIVATE KEY|[Bb]earer |://[^ /:@]+:[^ /@]+@'
        ])
        AND (v.fragmentador < 0 OR coalesce(f.nome_arquivo, '') !~* '\.pdf$'));

-- +goose Down
UPDATE versoes_conhecimento SET fragmentador = CASE WHEN fragmentador < 0 THEN -6 ELSE 6 END WHERE abs(fragmentador) = 7;
