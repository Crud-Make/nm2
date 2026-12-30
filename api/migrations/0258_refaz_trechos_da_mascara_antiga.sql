-- Spec 115, item 18. Dono: conhecimento. A máscara de senha antiga apagava a palavra depois de "Pinheiro -", "polo passivo:" e parecidos. O corte 6 é o da
-- máscara nova. Só a fonte com trecho mascarado fica no 5, e o conhecimento.refragmentar a refaz do original ao subir, sem vetor novo se
-- nada mudar; as outras passam ao 6 sem reler. O PDF lido por inteiro também passa: a tabela em imagem dele já foi lida.

-- +goose Up
UPDATE versoes_conhecimento v SET fragmentador = CASE WHEN v.fragmentador < 0 THEN -6 ELSE 6 END
WHERE abs(v.fragmentador) = 5
  AND NOT EXISTS (
      SELECT 1 FROM trechos_conhecimento t
      JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id
      WHERE t.tenant_id = v.tenant_id AND t.versao_id = v.id
        AND (t.conteudo LIKE '%[CREDENCIAL_REMOVIDA]%' OR t.conteudo LIKE '%[protegida]%')
        AND (v.fragmentador < 0 OR coalesce(f.nome_arquivo, '') !~* '\.pdf$'));

-- +goose Down
UPDATE versoes_conhecimento SET fragmentador = CASE WHEN fragmentador < 0 THEN -5 ELSE 5 END WHERE abs(fragmentador) = 6;
