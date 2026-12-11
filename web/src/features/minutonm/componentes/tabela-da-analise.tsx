import { Button } from "@/ui/button";

import { useBaixarPlanilhaDoLote } from "../api/arquivos-do-lote";
import type { LinhaDoLote, Lote } from "../api/lotes";
import { BotaoDeBaixar, contarLinhas, EstadoDaLinha } from "./estado-da-linha";
import { TabelaDoLote } from "./tabela-do-lote";

interface Props {
  lote: Lote;
  aoAbrir: (minutaId: string) => void;
}

// uma linha por cliente e uma coluna por pergunta; relê enquanto alguma Análise gera
export function TabelaDaAnalise({ lote, aoAbrir }: Props) {
  const baixar = useBaixarPlanilhaDoLote(lote.id);
  const linhas = lote.linhas ?? [];
  const colunas = lote.colunas ?? [];
  const conta = contarLinhas(linhas);
  if (linhas.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        Nenhum cliente neste lote.
      </p>
    );
  }
  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <p className="text-sm text-texto-2 tabular-nums">
          {conta.prontas} de {linhas.length} prontas
          {conta.gerando > 0 && ` · ${conta.gerando} gerando`}
          {conta.ruins > 0 && ` · ${conta.ruins} não geradas`}
        </p>
        <BotaoDeBaixar
          baixar={baixar}
          valor={undefined}
          rotulo="Baixar planilha"
          desligado={conta.prontas === 0}
        />
      </div>
      <TabelaDoLote
        legenda="Respostas das análises por cliente"
        primeira={
          <th scope="col" className="px-2 py-2 font-medium">
            Cliente
          </th>
        }
        colunas={colunas}
      >
        {linhas.map((l) => (
          <LinhaDaAnalise
            key={l.numero}
            linha={l}
            colunas={colunas}
            aoAbrir={aoAbrir}
          />
        ))}
      </TabelaDoLote>
    </div>
  );
}

interface PropsDaLinha {
  linha: LinhaDoLote;
  colunas: string[];
  aoAbrir: (minutaId: string) => void;
}

function LinhaDaAnalise({ linha, colunas, aoAbrir }: PropsDaLinha) {
  const minutaId = linha.minutaId;
  return (
    <tr className="align-top">
      <th scope="row" className="px-2 py-2 font-medium">
        {linha.contatoNome ?? `Cliente ${linha.numero}`}
      </th>
      {colunas.map((c) => (
        <td key={c} className="max-w-64 px-2 py-2">
          {linha.valores[c] ?? ""}
        </td>
      ))}
      <td className="px-2 py-2">
        <EstadoDaLinha linha={linha} />
      </td>
      <td className="px-2 py-2 text-right">
        {linha.estado === "pronta" && minutaId !== undefined && (
          <Button
            variante="contorno"
            className="h-8"
            onClick={() => aoAbrir(minutaId)}
          >
            Abrir análise
          </Button>
        )}
      </td>
    </tr>
  );
}
