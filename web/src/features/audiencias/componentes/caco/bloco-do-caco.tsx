import { useId, useState } from "react";

import { EstadoVazio } from "@/ui/estado";

import { DIA_E_HORA } from "../../datas";
import { TIPOS, type AudienciaDaLista } from "../../rotulos";
import { LogoDoCaco } from "./caco-animado";
import { PedidoDoCaco } from "./pedido-do-caco";
import "./caco.css";

// título livre da equipe; sem ele, "<Tipo> · <Cliente>" (spec 080, item 8)
export function nomeDaAudiencia(a: AudienciaDaLista): string {
  const titulo = a.titulo?.trim();
  if (titulo !== undefined && titulo !== "") return titulo;
  return `${TIPOS[a.tipo] ?? "Audiência"} · ${a.cliente.nome}`;
}

// as próximas primeiro; as que já passaram vão para o fim da lista
function emOrdem(audiencias: AudienciaDaLista[]): AudienciaDaLista[] {
  const agora = Date.now();
  const futura = (a: AudienciaDaLista) => new Date(a.dataHora).getTime() >= agora;
  return [...audiencias].sort((x, y) => {
    if (futura(x) !== futura(y)) return futura(x) ? -1 : 1;
    return x.dataHora.localeCompare(y.dataHora);
  });
}

// spec 081: faixa Midnight Navy com a logo do Caco; no escuro, Royal Deep Blue
export function CabecalhoDoCaco({ id, children }: { id: string; children?: string }) {
  return (
    <div className="flex items-center gap-4 rounded-sm bg-(--caco-marinho) px-4 py-3">
      <LogoDoCaco largura={128} />
      <div className="min-w-0">
        <h2 id={id} className="text-base font-semibold text-(--caco-marinho-texto)">
          Caco prepara a audiência
        </h2>
        {children !== undefined && (
          <p className="text-xs text-(--caco-marinho-suave)">{children}</p>
        )}
      </div>
    </div>
  );
}

interface EscolhaProps {
  itens: AudienciaDaLista[];
  id: string;
  aoEscolher: (id: string) => void;
}

function Escolha({ itens, id, aoEscolher }: EscolhaProps) {
  const campo = useId();
  return (
    <div className="space-y-1.5">
      <label htmlFor={campo} className="text-sm font-medium text-(--caco-titulo)">
        Audiência
      </label>
      <select
        id={campo}
        value={id}
        onChange={(e) => aoEscolher(e.target.value)}
        className="h-9 w-full rounded-sm border border-(--caco-borda) bg-card px-2 text-sm text-foreground focus-visible:ring-2 focus-visible:ring-(--caco-azul) focus-visible:outline-none"
      >
        {itens.map((a) => (
          <option key={a.id} value={a.id}>
            {nomeDaAudiencia(a)} — {DIA_E_HORA.format(new Date(a.dataHora))}
          </option>
        ))}
      </select>
    </div>
  );
}

// spec 080, item 7: o bloco do Caco na tela de audiências
export function BlocoDoCaco({ audiencias }: { audiencias: AudienciaDaLista[] }) {
  const titulo = useId();
  const itens = emOrdem(audiencias);
  const [escolhida, setEscolhida] = useState<string>();
  const a = itens.find((x) => x.id === escolhida) ?? itens[0];
  return (
    <section
      aria-labelledby={titulo}
      className="caco overflow-hidden rounded-md border border-(--caco-borda) bg-card"
    >
      <CabecalhoDoCaco id={titulo}>
        Resumo do processo ou perguntas para as testemunhas, para revisar antes de usar.
      </CabecalhoDoCaco>
      <div className="space-y-4 px-4 py-4">
        {a === undefined ? (
          <EstadoVazio titulo="Nenhuma audiência para preparar">
            Cadastre uma audiência e o Caco prepara o resumo e as perguntas.
          </EstadoVazio>
        ) : (
          <>
            <Escolha itens={itens} id={a.id} aoEscolher={setEscolhida} />
            <PedidoDoCaco key={a.id} a={a} />
          </>
        )}
      </div>
    </section>
  );
}
