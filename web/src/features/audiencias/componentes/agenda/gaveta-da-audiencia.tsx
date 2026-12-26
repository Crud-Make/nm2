import { useEffect } from "react";

import { Button } from "@/ui/button";

import { useRotuloDoTipo, useTituloDa } from "../../api/audiencias";
import { DATA_POR_EXTENSO, faixaDe } from "../../datas";
import type { AudienciaDaLista } from "../../rotulos";
import { PreparoDaGaveta } from "./preparo-da-gaveta";
import { Sala, modalidade } from "./sala";
import { TestemunhasDaGaveta } from "./testemunhas-da-gaveta";

function Dado({ rotulo, valor }: { rotulo: string; valor: string }) {
  return (
    <div>
      <dt className="text-[11px] font-medium tracking-wide text-(--agenda-suave) uppercase">
        {rotulo}
      </dt>
      <dd className="mt-0.5 text-sm">{valor}</dd>
    </div>
  );
}

function Dados({ a }: { a: AudienciaDaLista }) {
  const tipo = useRotuloDoTipo();
  return (
    <dl className="grid grid-cols-2 gap-x-4 gap-y-3">
      <Dado rotulo="Tipo" valor={tipo(a.tipo)} />
      <Dado rotulo="Modalidade" valor={modalidade(a)} />
      <Dado rotulo="Processo" valor={a.numeroProcesso ?? "Sem processo ligado"} />
      <Dado rotulo="Preparo" valor={`${a.preparo}% · ${a.semaforo.rotulo}`} />
      <Dado rotulo="Advogado" valor={a.advogado?.nome ?? "Sem advogado definido"} />
      {a.local !== undefined && <Dado rotulo="Local" valor={a.local} />}
    </dl>
  );
}

interface Props {
  a: AudienciaDaLista;
  aoFechar: () => void;
  aoAbrirPagina: (id: string) => void;
}

function useFecharComEsc(aoFechar: () => void) {
  useEffect(() => {
    const tecla = (e: KeyboardEvent) => e.key === "Escape" && aoFechar();
    window.addEventListener("keydown", tecla);
    return () => window.removeEventListener("keydown", tecla);
  }, [aoFechar]);
}

function Topo({ a, aoFechar }: { a: AudienciaDaLista; aoFechar: () => void }) {
  const tituloDa = useTituloDa();
  return (
    <header className="flex items-start justify-between gap-3 bg-(--agenda-marinho) px-4 py-3 text-(--agenda-marinho-texto)">
      <div className="min-w-0">
        <h2 id="titulo-da-gaveta" className="truncate text-base font-semibold">
          {tituloDa(a)}
        </h2>
        <p className="mt-0.5 truncate text-sm text-(--agenda-marinho-texto)">{a.cliente.nome}</p>
        <p className="mt-0.5 text-sm text-(--agenda-marinho-suave) first-letter:uppercase">
          {DATA_POR_EXTENSO.format(new Date(a.dataHora))}, {faixaDe(a)}
        </p>
      </div>
      <button
        type="button"
        onClick={aoFechar}
        className="h-8 rounded-md px-2 text-sm hover:bg-white/10"
      >
        Fechar
      </button>
    </header>
  );
}

// spec 079, cenário 3: o painel da audiência ao lado, sem sair da semana
export function GavetaDaAudiencia({ a, aoFechar, aoAbrirPagina }: Props) {
  useFecharComEsc(aoFechar);
  return (
    <div className="fixed inset-0 z-40">
      <button
        type="button"
        aria-label="Fechar painel"
        onClick={aoFechar}
        className="absolute inset-0 bg-black/30"
      />
      <aside
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-da-gaveta"
        className="absolute inset-y-0 right-0 flex w-full max-w-[520px] flex-col border-l border-(--agenda-linha) bg-background"
      >
        <Topo a={a} aoFechar={aoFechar} />
        <div className="flex-1 space-y-4 overflow-y-auto px-4 py-3">
          <div className="flex flex-wrap items-center gap-2">
            <Sala a={a} grande />
            <Button variante="contorno" onClick={() => aoAbrirPagina(a.id)}>
              Abrir audiência
            </Button>
          </div>
          <Dados a={a} />
          <TestemunhasDaGaveta audienciaId={a.id} />
          <PreparoDaGaveta a={a} />
        </div>
      </aside>
    </div>
  );
}
