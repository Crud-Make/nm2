import { useState } from "react";

import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useModelos } from "../api/modelos";
import type { ModeloProducao, TipoProducao } from "../api/tipos";
import { CartaoDoModelo } from "./cartao-do-modelo";
import { AREAS_JURIDICAS } from "./constantes";
import { DocumentosRecentes } from "./documentos-recentes";

interface Props {
  tipo: TipoProducao;
  busca: string;
  aoUsar: (m: ModeloProducao) => void;
  aoEditar: (m: ModeloProducao) => void;
  aoAbrirDocumento: (id: string) => void;
}

const GRADE = "grid gap-3 sm:grid-cols-2 lg:grid-cols-3";

export function GaleriaDeModelos({ tipo, busca, aoUsar, aoEditar, aoAbrirDocumento }: Props) {
  const consulta = useModelos(tipo, busca);
  const [area, setArea] = useState("todas");
  return (
    <div className="space-y-4">
      {tipo === "peticao" && <FiltroDeArea ativa={area} aoEscolher={setArea} />}
      {consulta.isPending ? (
        <Carregando rotulo="Lendo os modelos">
          <div className={GRADE}>
            <Esqueleto className="h-40" />
            <Esqueleto className="h-40" />
            <Esqueleto className="h-40" />
          </div>
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler os modelos."
          aoTentar={() => void consulta.refetch()}
        />
      ) : (
        <Lista
          modelos={consulta.data.filter((m) => area === "todas" || m.area === area)}
          aoUsar={aoUsar}
          aoEditar={aoEditar}
        />
      )}
      <DocumentosRecentes tipo={tipo} aoAbrir={aoAbrirDocumento} />
    </div>
  );
}

function Lista({
  modelos,
  aoUsar,
  aoEditar,
}: {
  modelos: ModeloProducao[];
  aoUsar: (m: ModeloProducao) => void;
  aoEditar: (m: ModeloProducao) => void;
}) {
  if (modelos.length === 0) {
    return (
      <div className="rounded-lg border py-10">
        <EstadoVazio titulo="Nenhum modelo encontrado">
          Ajuste os filtros ou crie um novo modelo
        </EstadoVazio>
      </div>
    );
  }
  return (
    <ul className={GRADE}>
      {modelos.map((m) => (
        <CartaoDoModelo
          key={m.id}
          modelo={m}
          aoUsar={() => aoUsar(m)}
          aoEditar={() => aoEditar(m)}
        />
      ))}
    </ul>
  );
}

function FiltroDeArea({ ativa, aoEscolher }: { ativa: string; aoEscolher: (a: string) => void }) {
  const opcoes = [["todas", "Todas as áreas"], ...AREAS_JURIDICAS.map((a) => [a, a])];
  return (
    <div className="flex gap-2 overflow-x-auto pb-1">
      {opcoes.map(([valor, rotulo]) => (
        <button
          key={valor}
          type="button"
          aria-pressed={ativa === valor}
          onClick={() => aoEscolher(valor ?? "todas")}
          className={`shrink-0 rounded-full border px-3 py-1.5 text-sm ${ativa === valor ? "border-primary bg-primary text-primary-foreground" : "bg-card text-muted-foreground hover:bg-pairar"}`} // unslop-ignore: filtro de área é pílula no NM ONE
        >
          {rotulo}
        </button>
      ))}
    </div>
  );
}
