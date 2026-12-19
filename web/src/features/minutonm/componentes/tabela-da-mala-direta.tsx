import {
  useBaixarDocumentosDoLote,
  useBaixarDocxDaLinha,
} from "../api/arquivos-do-lote";
import type { LinhaDoLote, Lote } from "../api/lotes";
import { BotaoDeBaixar, contarLinhas, EstadoDaLinha } from "./estado-da-linha";
import { TabelaDoLote } from "./tabela-do-lote";

// as duas primeiras colunas da planilha bastam para achar a linha
const COLUNAS_VISIVEIS = 2;

// uma linha por destinatário; a linha com erro diz o motivo e fica fora do .zip
export function TabelaDaMalaDireta({ lote }: { lote: Lote }) {
  const todos = useBaixarDocumentosDoLote(lote.id);
  const linhas = lote.linhas ?? [];
  const colunas = (lote.colunas ?? []).slice(0, COLUNAS_VISIVEIS);
  const conta = contarLinhas(linhas);
  if (linhas.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        A planilha deste lote não tem linhas.
      </p>
    );
  }
  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <p className="text-sm text-texto-2 tabular-nums">
          {conta.prontas} {conta.prontas === 1 ? "pronta" : "prontas"}
          {conta.ruins > 0 && ` · ${conta.ruins} com erro (ficam fora do .zip)`}
        </p>
        <BotaoDeBaixar
          baixar={todos}
          valor={undefined}
          rotulo="Baixar todos (.zip)"
          desligado={conta.prontas === 0}
        />
      </div>
      <TabelaDoLote
        legenda="Documentos da mala direta por linha da planilha"
        primeira={
          <th scope="col" className="px-2 py-2 text-right font-medium">
            Linha
          </th>
        }
        colunas={colunas}
      >
        <LinhasDaMalaDireta
          loteId={lote.id}
          linhas={linhas}
          colunas={colunas}
        />
      </TabelaDoLote>
    </div>
  );
}

interface PropsDasLinhas {
  loteId: string;
  linhas: LinhaDoLote[];
  colunas: string[];
}

function LinhasDaMalaDireta({ loteId, linhas, colunas }: PropsDasLinhas) {
  const baixar = useBaixarDocxDaLinha(loteId);
  return (
    <>
      {linhas.map((l) => (
        <tr
          key={l.numero}
          className={
            l.estado === "erro" ? "bg-destructive/5 align-top" : "align-top"
          }
        >
          <td className="px-2 py-2 text-right tabular-nums">{l.numero}</td>
          {colunas.map((c) => (
            <td key={c} className="max-w-64 truncate px-2 py-2">
              {l.valores[c] ?? ""}
            </td>
          ))}
          <td className="px-2 py-2">
            <EstadoDaLinha linha={l} />
          </td>
          <td className="px-2 py-2 text-right">
            {l.estado === "pronta" && (
              <BotaoDeBaixar
                baixar={baixar}
                valor={l.numero}
                rotulo="Baixar .docx"
                nome={`Baixar .docx da linha ${l.numero}`}
              />
            )}
          </td>
        </tr>
      ))}
    </>
  );
}
