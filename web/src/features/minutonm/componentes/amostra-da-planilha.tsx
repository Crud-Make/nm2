import type { PlanilhaDoLote } from "../api/arquivos-do-lote";

// colunas e as 3 primeiras linhas, para conferir antes de gerar
export function AmostraDaPlanilha({ planilha }: { planilha: PlanilhaDoLote }) {
  const amostra = planilha.amostra ?? [];
  return (
    <div className="space-y-2">
      <p className="text-sm">
        <span className="font-medium">{planilha.nomeArquivo}</span>
        <span className="text-muted-foreground">
          {" "}
          · <span className="tabular-nums">{planilha.linhas}</span>{" "}
          {planilha.linhas === 1 ? "linha" : "linhas"} ·{" "}
          {planilha.colunas.length}{" "}
          {planilha.colunas.length === 1 ? "coluna" : "colunas"}
        </span>
      </p>
      <TabelaDaAmostra planilha={planilha} />
      {amostra.length > 0 && planilha.linhas > amostra.length && (
        <p className="text-sm text-muted-foreground">
          {amostra.length === 1
            ? "Mostrando a primeira linha."
            : `Mostrando as ${amostra.length} primeiras linhas.`}
        </p>
      )}
    </div>
  );
}

function TabelaDaAmostra({ planilha }: { planilha: PlanilhaDoLote }) {
  const amostra = planilha.amostra ?? [];
  return (
    <div className="overflow-x-auto border-y border-border">
      <table className="w-full text-left text-sm">
        <caption className="sr-only">Amostra da planilha</caption>
        <thead>
          <tr className="border-b border-border text-texto-2">
            {planilha.colunas.map((c) => (
              <th
                key={c}
                scope="col"
                className="px-2 py-1 font-medium whitespace-nowrap"
              >
                {c}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="divide-y divide-border">
          {amostra.map((linha, i) => (
            <tr key={i}>
              {planilha.colunas.map((c) => (
                <td key={c} className="max-w-48 truncate px-2 py-1">
                  {linha[c] ?? ""}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
