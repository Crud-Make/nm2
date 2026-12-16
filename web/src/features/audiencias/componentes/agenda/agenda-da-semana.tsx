import { useState } from "react";

import { Button } from "@/ui/button";
import { EstadoErro } from "@/ui/estado";

import { useAudiencias, useProximaAudiencia, type FiltrosDaApi } from "../../api/audiencias";
import {
  DIA_E_HORA_POR_EXTENSO,
  diaDe,
  inicioDaSemana,
  inicioDoDia,
  rotuloDaSemana,
  somarDias,
} from "../../datas";
import type { AudienciaDaLista } from "../../rotulos";
import "./agenda.css";
import { GavetaDaAudiencia } from "./gaveta-da-audiencia";
import { EsqueletoDaSemana, Semana } from "./semana";

type Filtros = Omit<FiltrosDaApi, "de" | "ate" | "proximas">;

function Navegacao(p: { segunda: string; aoIr: (segunda: string) => void; hoje: string }) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-(--agenda-marinho) px-3 py-2 text-(--agenda-marinho-texto)">
      <h2 className="text-sm font-semibold first-letter:uppercase">{rotuloDaSemana(p.segunda)}</h2>
      <div className="flex items-center gap-1">
        <button
          type="button"
          aria-label="Semana anterior"
          onClick={() => p.aoIr(somarDias(p.segunda, -7))}
          className="h-8 w-8 rounded-md text-lg hover:bg-white/10"
        >
          ‹
        </button>
        <button
          type="button"
          onClick={() => p.aoIr(inicioDaSemana(p.hoje))}
          className="h-8 rounded-md border border-white/25 px-3 text-xs font-medium hover:bg-white/10"
        >
          Hoje
        </button>
        <button
          type="button"
          aria-label="Próxima semana"
          onClick={() => p.aoIr(somarDias(p.segunda, 7))}
          className="h-8 w-8 rounded-md text-lg hover:bg-white/10"
        >
          ›
        </button>
      </div>
    </div>
  );
}

function SemanaVazia({ aoIr }: { aoIr: (segunda: string) => void }) {
  const proxima = useProximaAudiencia();
  const a = proxima.data;
  return (
    <div className="flex flex-col items-center gap-2 rounded-lg border border-(--agenda-linha) bg-(--agenda-coluna) p-8 text-center">
      <p className="text-sm font-medium text-(--agenda-cartao-texto)">
        Nenhuma audiência nesta semana
      </p>
      {a !== undefined && (
        <>
          <p className="text-sm text-(--agenda-suave) first-letter:uppercase">
            Próxima: {a.cliente.nome}, {DIA_E_HORA_POR_EXTENSO.format(new Date(a.dataHora))}
          </p>
          <Button
            variante="contorno"
            className="h-8"
            onClick={() => aoIr(inicioDaSemana(diaDe(a.dataHora)))}
          >
            Ir para a semana dela
          </Button>
        </>
      )}
    </div>
  );
}

function Conteudo(p: {
  filtros: Filtros;
  segunda: string;
  hoje: string;
  aoIr: (s: string) => void;
  aoAbrir: (a: AudienciaDaLista) => void;
}) {
  const lista = useAudiencias({
    ...p.filtros,
    de: inicioDoDia(p.segunda),
    ate: inicioDoDia(somarDias(p.segunda, 7)),
  });
  if (lista.isPending) return <EsqueletoDaSemana />;
  if (lista.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar a agenda. Confira a conexão e tente de novo."
        aoTentar={() => void lista.refetch()}
      />
    );
  }
  if (lista.data.itens.length === 0) return <SemanaVazia aoIr={p.aoIr} />;
  return <Semana segunda={p.segunda} hoje={p.hoje} itens={lista.data.itens} aoAbrir={p.aoAbrir} />;
}

// spec 079: a semana de audiências, padrão em /audiencias
export function AgendaDaSemana(p: { filtros: Filtros; aoAbrirPagina: (id: string) => void }) {
  const [hoje] = useState(() => diaDe(new Date()));
  const [segunda, setSegunda] = useState(() => inicioDaSemana(hoje));
  const [aberta, setAberta] = useState<AudienciaDaLista>();
  return (
    <div className="agenda-audiencias space-y-3">
      <Navegacao segunda={segunda} hoje={hoje} aoIr={setSegunda} />
      <Conteudo
        filtros={p.filtros}
        segunda={segunda}
        hoje={hoje}
        aoIr={setSegunda}
        aoAbrir={setAberta}
      />
      {aberta !== undefined && (
        <GavetaDaAudiencia
          a={aberta}
          aoFechar={() => setAberta(undefined)}
          aoAbrirPagina={p.aoAbrirPagina}
        />
      )}
    </div>
  );
}
