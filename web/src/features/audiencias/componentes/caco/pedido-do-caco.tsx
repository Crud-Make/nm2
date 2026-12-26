import { useState } from "react";

import { Button } from "@/ui/button";
import { EstadoErro } from "@/ui/estado";

import {
  ErroDoPreparo,
  usePrepararAudiencia,
  type ModoDoPreparo,
  type PedidoDePreparo,
} from "../../api/preparo-ia";
import type { AudienciaDaLista } from "../../rotulos";
import { CampoDoProcesso } from "../agenda/campo-do-processo";
import { ResultadoDoPreparo } from "../agenda/resultado-do-preparo";
import { CacoPreparando } from "./caco-animado";

const MINIMO_DO_COMANDO = 3;
type Modo = Exclude<ModoDoPreparo, "livre">;
type Preparo = ReturnType<typeof usePrepararAudiencia>;

const MODOS: { modo: Modo; rotulo: string }[] = [
  { modo: "resumo", rotulo: "Resumo do processo" },
  { modo: "perguntas", rotulo: "Perguntas para as testemunhas" },
];

function EscolhaDoModo({ modo, aoEscolher }: { modo: Modo; aoEscolher: (m: Modo) => void }) {
  return (
    <div
      role="group"
      aria-label="O que preparar"
      className="flex w-full overflow-hidden rounded-sm border border-(--caco-royal)"
    >
      {MODOS.map((m) => (
        <button
          key={m.modo}
          type="button"
          aria-pressed={modo === m.modo}
          onClick={() => aoEscolher(m.modo)}
          className="min-h-8 flex-1 px-3 py-1.5 text-sm leading-tight font-medium text-(--caco-titulo) not-last:border-r not-last:border-(--caco-royal) hover:bg-(--caco-claro) focus-visible:ring-2 focus-visible:ring-(--caco-azul) focus-visible:outline-none focus-visible:ring-inset aria-pressed:bg-(--caco-royal) aria-pressed:text-(--caco-royal-texto) aria-pressed:hover:bg-(--caco-royal)"
        >
          {m.rotulo}
        </button>
      ))}
    </div>
  );
}

function usePedido(preparo: Preparo) {
  const [modo, setModo] = useState<Modo>("resumo");
  const [texto, setTexto] = useState("");
  const [comando, setComando] = useState("");
  const pedir = () => {
    // com pedido escrito, o Caco segue o pedido (modo livre); sem ele, o modo escolhido
    const pedido: PedidoDePreparo = {
      modo: comando.trim() === "" ? modo : "livre",
    };
    if (texto.trim() !== "") pedido.textoDoProcesso = texto.trim();
    if (comando.trim() !== "") pedido.comando = comando.trim();
    preparo.mutate(pedido);
  };
  const comandoCurto = comando.trim() !== "" && comando.trim().length < MINIMO_DO_COMANDO;
  return {
    modo,
    setModo,
    texto,
    setTexto,
    comando,
    setComando,
    pedir,
    comandoCurto,
  };
}

function Situacao({ a, preparo }: { a: AudienciaDaLista; preparo: Preparo }) {
  if (preparo.isPending) return <CacoPreparando modo={preparo.variables?.modo ?? "resumo"} />;
  if (preparo.isError) {
    const mensagem =
      preparo.error instanceof ErroDoPreparo
        ? preparo.error.message
        : "Não foi possível preparar agora.";
    const tentar = () => preparo.variables !== undefined && preparo.mutate(preparo.variables);
    return <EstadoErro mensagem={mensagem} aoTentar={tentar} />;
  }
  return preparo.data === undefined ? null : <ResultadoDoPreparo a={a} p={preparo.data} />;
}

function AvisoDoProcesso({
  a,
  aberto,
  aoAbrir,
}: {
  a: AudienciaDaLista;
  aberto: boolean;
  aoAbrir: () => void;
}) {
  if (a.processoId === undefined)
    return (
      <p className="text-xs text-(--caco-suave)">
        Sem processo ligado: anexe o processo (texto ou PDF) para o Caco ler.
      </p>
    );
  return (
    <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-(--caco-suave)">
      <span>Processo {a.numeroProcesso ?? "ligado"}: o Caco lê sozinho.</span>
      {!aberto && (
        <button
          type="button"
          onClick={aoAbrir}
          className="font-medium text-(--caco-azul) underline underline-offset-2 hover:text-(--caco-azul-forte)"
        >
          Anexar o processo
        </button>
      )}
    </div>
  );
}

// spec 080, item 7: escolher resumo ou perguntas, anexar o processo se faltar e pedir ao Caco
export function PedidoDoCaco({ a }: { a: AudienciaDaLista }) {
  const preparo = usePrepararAudiencia(a.id);
  const p = usePedido(preparo);
  const [aberto, setAberto] = useState(a.processoId === undefined);
  return (
    <div className="caco space-y-3">
      <EscolhaDoModo modo={p.modo} aoEscolher={p.setModo} />
      <AvisoDoProcesso a={a} aberto={aberto} aoAbrir={() => setAberto(true)} />
      {aberto && (
        <CampoDoProcesso
          texto={p.texto}
          comando={p.comando}
          aoMudarTexto={p.setTexto}
          aoMudarComando={p.setComando}
        />
      )}
      <Button
        className="h-8 rounded-sm bg-(--caco-azul) text-(--caco-azul-texto) hover:bg-(--caco-azul-forte) focus-visible:ring-(--caco-azul) focus-visible:ring-offset-2"
        disabled={preparo.isPending || p.comandoCurto}
        onClick={p.pedir}
      >
        {preparo.isPending ? "Caco preparando…" : "Pedir ao Caco"}
      </Button>
      <Situacao a={a} preparo={preparo} />
    </div>
  );
}
