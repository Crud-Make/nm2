import { useState } from "react";

import { Button } from "@/ui/button";
import { EstadoErro } from "@/ui/estado";

import { useAudiencias, useProximaAudiencia, useTituloDa } from "../../api/audiencias";
import {
  DIA_E_HORA_POR_EXTENSO,
  diaDe,
  inicioDaSemana,
  inicioDoDia,
  rotuloDaSemana,
  somarDias,
} from "../../datas";
import type { AudienciaDaLista } from "../../rotulos";
import { EsqueletoDaSemana, Semana } from "./semana";

function Navegacao(p: { segunda: string; aoIr: (segunda: string) => void; hoje: string }) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg bg-(--agenda-marinho) px-3 py-1 text-(--agenda-marinho-texto)">
      <h2 className="text-sm font-semibold first-letter:uppercase">{rotuloDaSemana(p.segunda)}</h2>
      <div className="flex items-center gap-1">
        <button
          type="button"
          aria-label="Semana anterior"
          onClick={() => p.aoIr(somarDias(p.segunda, -7))}
          className="h-7 w-7 rounded-md text-base hover:bg-white/10"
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
          className="h-7 w-7 rounded-md text-base hover:bg-white/10"
        >
          ›
        </button>
      </div>
    </div>
  );
}

function SemanaVazia({ aoIr }: { aoIr: (segunda: string) => void }) {
  const proxima = useProximaAudiencia();
  const tituloDa = useTituloDa();
  const a = proxima.data;
  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-lg border border-(--agenda-linha) bg-(--agenda-gelo) px-3 py-1.5 text-sm">
      <p className="font-medium text-(--agenda-cartao-texto)">Nenhuma audiência nesta semana.</p>
      {a !== undefined && (
        <>
          <p className="text-(--agenda-suave)">
            Próxima: {tituloDa(a)}, {DIA_E_HORA_POR_EXTENSO.format(new Date(a.dataHora))}
          </p>
          <Button
            variante="contorno"
            className="h-7 text-xs"
            onClick={() => aoIr(inicioDaSemana(diaDe(a.dataHora)))}
          >
            Ir para a semana dela
          </Button>
        </>
      )}
    </div>
  );
}

interface PropsDoConteudo {
  segunda: string;
  hoje: string;
  aoIr: (s: string) => void;
  aoAbrir: (a: AudienciaDaLista) => void;
  aoNovaEm: (dataHora: string) => void;
}

function Conteudo(p: PropsDoConteudo) {
  const lista = useAudiencias({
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
  const { itens } = lista.data;
  return (
    <>
      {itens.length === 0 && <SemanaVazia aoIr={p.aoIr} />}
      <Semana
        segunda={p.segunda}
        hoje={p.hoje}
        itens={itens}
        aoAbrir={p.aoAbrir}
        aoNovaEm={p.aoNovaEm}
      />
    </>
  );
}

// spec 079 e 080: a semana com horários; clicar num horário vazio abre Nova audiência
export function AgendaDaSemana(p: Pick<PropsDoConteudo, "aoAbrir" | "aoNovaEm">) {
  const [hoje] = useState(() => diaDe(new Date()));
  const [segunda, setSegunda] = useState(() => inicioDaSemana(hoje));
  return (
    <div className="space-y-3">
      <Navegacao segunda={segunda} hoje={hoje} aoIr={setSegunda} />
      <Conteudo segunda={segunda} hoje={hoje} aoIr={setSegunda} {...p} />
    </div>
  );
}
