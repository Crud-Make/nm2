# 023 — PDF da minuta gerado no servidor

- **Status:** aprovada pelo Thiago em 05/11/2026 (spec 056, A DEFINIR 4: "aprovado a 056", com a proposta)
- **Contexto:** a decisão 011 exporta o PDF pela impressão do navegador ("Salvar como PDF"); a spec 056, item 25, pede
  "Baixar PDF" igual ao .docx (timbrado, rodapé com página). Esta decisão **troca só a linha "Exportar PDF" da 011**; o
  resto da 011 fica. (Não confundir com a 019, que é ler texto de PDF no navegador.)

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Como | Converter o .docx que o servidor já gera (decisão 011, `docx.go`) para PDF com o LibreOffice sem tela: `soffice --headless --convert-to pdf --outdir <tmp> <arquivo>.docx` ([parâmetros de início do LibreOffice](https://help.libreoffice.org/latest/en-US/text/shared/guide/start_parameters.html)), por `exec.CommandContext` com timeout de 60 s, como o `pdftotext` e o `ffmpeg` (decisões 011 e 008) | Chrome sem tela (peça pesada, e o PDF sairia do HTML, diferente do .docx); biblioteca Go de PDF (reescrever o layout do Word à mão); manter a impressão do navegador (não fica igual ao .docx nem sai pelo agente) |
| Onde | Pacote em `back/internal/minutas`, atrás de uma função `paraPDF(ctx, docx) ([]byte, error)`; pasta temporária própria por pedido, apagada no fim; perfil do LibreOffice em pasta temporária (`-env:UserInstallation=file://<tmp>`), para dois pedidos ao mesmo tempo não brigarem | Instância do LibreOffice fixa em segundo plano |
| Imagem | A imagem da API ganha `libreoffice-writer-nogui` (só o Writer, sem interface) e as fontes que o timbrado usa; o CI instala o mesmo para o teste | LibreOffice completo |
| Limites | Um por vez por escritório (fila do River, como as outras exportações), 60 s por conversão; acima disso, "não foi possível gerar o PDF, tente de novo" com o .docx disponível | Conversão sem limite |

## Consequências

- A imagem cresce (algumas centenas de MB com o Writer); medir no primeiro build e dizer no PR.
- Teste: o PDF gerado tem o mesmo número de páginas que o .docx e o texto do rodapé "Página N de M" (`pdftotext`, já na imagem).
- No Xavi: instalar o pacote do Writer antes do merge da parte E, como o `tesseract-data-por` na 011.
- Voltar atrás: o botão volta a abrir a impressão do navegador (o código da 011 continua lá).
