# 042 — O Caco só vai ao ar medido

- **Data:** 30/12/2026
- **Status:** aceita (Thiago, 30/12/2026: "pode corrigir o falso 'no ar' e depois criar a trava")

## Contexto

Em 30/12, 51 das 236 perguntas da bateria falhavam, e 50 eram das specs 115 e 116, publicadas sem medir com o modelo real. "Meça antes"
já era regra escrita e não foi seguida. A VPS publica a `main` sozinha a cada 2 minutos: mesclar já é publicar.

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Prova | `docs/medicoes/caco.txt`, com a impressão (resumo dos arquivos do Caco no commit), o total e a data, no mesmo PR | Guardar só o commit medido: muda no merge e a prova se perde |
| Quem grava | `scripts/eval-caco-registros.sh`, no fim da bateria inteira | Escrever à mão |
| Quando não grava | Bateria incompleta, falha em sigilo, segurança ou caso crítico, arquivo do Caco sem commit | Exigir todas certas: as mesmas perguntas oscilam (227 e 232 em duas medições) |
| Onde recusa | `atualiza-vps.sh`, antes de mexer em banco, API ou site, também com `--forcar`; e `deploy-rapido.sh`, antes de montar | Só no `deploy-rapido.sh`: o timer passaria por cima |
| No `git push` | Só avisa: o branch sobe antes de ser medido | Barrar |

## Consequências

- **Caco sem medição na `main` para a publicação de tudo**, não só do Caco. Sai medindo ou revertendo o merge. Reverter o
  último merge não pede medição; reverter um com outro do Caco por cima pede, porque essa combinação nunca foi medida.
- Sem a chave de teste, nada do Caco é publicado, nem comentário.
- Total que cai não é recusado: aparece no diff do `caco.txt`, e o `supervisor` repete os casos que falharam (skill `caco-7`).
- A lista do que é Caco está em `caco-medido.sh`: as pastas dele, o que só ele usa (calculado pelos imports) e arquivo com "caco" no nome.
  Módulo que ele só consulta (as queries de tarefa, processo e controladoria, cálculo), migration e a configuração da VPS ficam de fora: mudança
  ali que mexe em resposta do Caco ainda depende da regra escrita.
- Mudar a lista muda a impressão e pede medição nova, ou a impressão recalculada quando o Caco é o mesmo desde o medido.
- A trava vale a partir da publicação seguinte à dela: não mesclar mudança do Caco junto.
- Evita esquecimento, não má-fé: quem escrever o arquivo à mão passa. O `supervisor` confere pelo relatório.
- A primeira linha foi escrita à mão: 227 de 236, da medição do #814; o código do Caco é o mesmo desde aquele merge (`528fd339`).

- Desde 31/12/2026 a linha `falharam` diz quais casos erraram, e o `scripts/compara-caco.sh` os repete nas duas versões.

**Voltar atrás:** reverter o merge desta decisão.
