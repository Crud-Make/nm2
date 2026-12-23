import { useState } from "react";

import type { components } from "@/api/esquema";
import { EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useJurimetria, type FiltroJurimetria } from "../api/processos";

type Grupo = components["schemas"]["GrupoJurimetria"];
type Chave = "vara" | "tribunal" | "area" | "situacao";

const TABELAS: {
  titulo: string;
  campo: keyof Omit<
    components["schemas"]["Jurimetria"],
    "total" | "comSentenca" | "mediaDiasAteSentenca"
  >;
  filtro?: Chave;
}[] = [
  { titulo: "Por vara", campo: "porVara", filtro: "vara" },
  { titulo: "Por tribunal", campo: "porTribunal", filtro: "tribunal" },
  { titulo: "Por área", campo: "porArea", filtro: "area" },
  { titulo: "Por situação", campo: "porSituacao", filtro: "situacao" },
  { titulo: "Posição do cliente", campo: "porPosicao" },
];

const dias = (d?: number) => (d === undefined ? "—" : `${d} dias`);

// Jurimetria (spec 066-F): números só dos processos do escritório; clicar numa linha filtra por ela.
export function Jurimetria() {
  const [filtro, setFiltro] = useState<FiltroJurimetria>({});
  const consulta = useJurimetria(filtro);
  if (consulta.isPending) return <Esqueleto className="h-64" />;
  if (consulta.isError)
    return (
      <EstadoErro
        mensagem="Não foi possível carregar a jurimetria. Tente de novo."
        aoTentar={() => void consulta.refetch()}
      />
    );
  const j = consulta.data;
  const ativos = (Object.entries(filtro) as [Chave, string][]).filter(([, v]) => v);
  return (
    <section className="min-h-0 space-y-3 overflow-y-auto">
      <div className="flex flex-wrap items-center gap-3 rounded-lg border bg-card p-3 text-sm">
        <span>
          <b className="tabular-nums">{j.total}</b> processos
        </span>
        <span>
          <b className="tabular-nums">{j.comSentenca}</b> com sentença
        </span>
        <span>
          Média até a sentença: <b className="tabular-nums">{dias(j.mediaDiasAteSentenca)}</b>
        </span>
        {ativos.map(([k, v]) => (
          <button
            key={k}
            type="button"
            className="rounded-full border px-2 py-0.5 text-xs hover:bg-muted"
            onClick={() => setFiltro({ ...filtro, [k]: undefined })}
          >
            {v} ×
          </button>
        ))}
      </div>
      {j.total === 0 ? (
        <EstadoVazio titulo="Nenhum processo neste recorte" />
      ) : (
        <div className="grid gap-3 md:grid-cols-2 2xl:grid-cols-3">
          {TABELAS.map((t) => (
            <Tabela
              key={t.campo}
              titulo={t.titulo}
              grupos={j[t.campo]}
              aoEscolher={
                t.filtro && !filtro[t.filtro]
                  ? (nome) => setFiltro({ ...filtro, [t.filtro as Chave]: nome })
                  : undefined
              }
            />
          ))}
        </div>
      )}
      <p className="text-xs text-muted-foreground">
        Dias contados da primeira movimentação registrada até a primeira movimentação lida como
        sentença.
      </p>
    </section>
  );
}

function Tabela(p: { titulo: string; grupos: Grupo[]; aoEscolher?: (nome: string) => void }) {
  const maior = Math.max(...p.grupos.map((g) => g.total), 1);
  return (
    <div className="rounded-lg border bg-card p-3">
      <h3 className="mb-2 text-xs font-semibold">{p.titulo}</h3>
      <table className="w-full text-xs">
        <thead className="text-muted-foreground">
          <tr>
            <th className="text-left font-normal">Nome</th>
            <th className="w-24 font-normal" />
            <th className="text-right font-normal">Total</th>
            <th className="text-right font-normal">Sentença</th>
            <th className="text-right font-normal">Média</th>
          </tr>
        </thead>
        <tbody>
          {p.grupos.map((g) => (
            <tr key={g.nome} className="border-t">
              <td className="max-w-40 truncate py-1">
                {p.aoEscolher ? (
                  <button
                    type="button"
                    className="hover:underline"
                    onClick={() => p.aoEscolher?.(g.nome)}
                  >
                    {g.nome}
                  </button>
                ) : (
                  g.nome
                )}
              </td>
              <td className="px-2">
                <svg viewBox="0 0 100 6" className="h-1.5 w-full" aria-hidden>
                  <rect width="100" height="6" rx="3" className="fill-muted" />
                  <rect
                    width={(g.total / maior) * 100}
                    height="6"
                    rx="3"
                    className="fill-primary"
                  />
                </svg>
              </td>
              <td className="text-right tabular-nums">{g.total}</td>
              <td className="text-right tabular-nums">{g.comSentenca}</td>
              <td className="text-right tabular-nums">{dias(g.mediaDiasAteSentenca)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
