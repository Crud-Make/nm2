import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import {
  ErroDoPreparo,
  usePrepararAudiencia,
  type ModoDoPreparo,
  type PedidoDePreparo,
} from "../../api/preparo-ia";
import type { AudienciaDaLista } from "../../rotulos";
import { CampoDoProcesso } from "./campo-do-processo";
import { ResultadoDoPreparo } from "./resultado-do-preparo";

const MINIMO_DO_COMANDO = 3;

function Gerando() {
  return (
    <Carregando rotulo="Preparando a audiência">
      <div className="space-y-2 rounded-md border border-(--agenda-cartao-borda) p-4">
        <Esqueleto className="h-5 w-2/3" />
        <Esqueleto className="h-3 w-full" />
        <Esqueleto className="h-3 w-11/12" />
        <Esqueleto className="h-3 w-4/5" />
      </div>
    </Carregando>
  );
}

function Resultado({
  a,
  preparo,
  aoTentar,
}: {
  a: AudienciaDaLista;
  preparo: ReturnType<typeof usePrepararAudiencia>;
  aoTentar: () => void;
}) {
  if (preparo.isPending) return <Gerando />;
  if (preparo.isError) {
    const mensagem =
      preparo.error instanceof ErroDoPreparo
        ? preparo.error.message
        : "Não foi possível preparar agora.";
    return <EstadoErro mensagem={mensagem} aoTentar={aoTentar} />;
  }
  return preparo.data === undefined ? null : <ResultadoDoPreparo a={a} p={preparo.data} />;
}

type Preparo = ReturnType<typeof usePrepararAudiencia>;

function Botoes({ ocupado, pedir }: { ocupado: boolean; pedir: (modo: ModoDoPreparo) => void }) {
  return (
    <div className="flex flex-wrap gap-2">
      <Button className="h-8" disabled={ocupado} onClick={() => pedir("resumo")}>
        Panorama do processo
      </Button>
      <Button
        className="h-8"
        variante="contorno"
        disabled={ocupado}
        onClick={() => pedir("perguntas")}
      >
        Perguntas para as testemunhas
      </Button>
    </div>
  );
}

function usePedido(preparo: Preparo) {
  const [texto, setTexto] = useState("");
  const [comando, setComando] = useState("");
  const pedir = (modo: ModoDoPreparo) => {
    const pedido: PedidoDePreparo = { modo };
    if (texto.trim() !== "") pedido.textoDoProcesso = texto.trim();
    if (comando.trim() !== "") pedido.comando = comando.trim();
    preparo.mutate(pedido);
  };
  return { texto, setTexto, comando, setComando, pedir };
}

function BlocoDoProcesso({ p, ocupado }: { p: ReturnType<typeof usePedido>; ocupado: boolean }) {
  return (
    <div className="space-y-2">
      <CampoDoProcesso
        texto={p.texto}
        comando={p.comando}
        aoMudarTexto={p.setTexto}
        aoMudarComando={p.setComando}
      />
      <Button
        className="h-8"
        disabled={ocupado || p.comando.trim().length < MINIMO_DO_COMANDO}
        onClick={() => p.pedir("livre")}
      >
        Gerar
      </Button>
    </div>
  );
}

// spec 079, cenários 4 a 6: com processo ligado gera direto; sem processo, o campo já aparece
export function PreparoDaGaveta({ a }: { a: AudienciaDaLista }) {
  const preparo = usePrepararAudiencia(a.id);
  const p = usePedido(preparo);
  const [campoAberto, setCampoAberto] = useState(a.processoId === undefined);
  return (
    <section
      aria-labelledby="titulo-preparo-gaveta"
      className="space-y-3 border-t border-(--agenda-linha) pt-4"
    >
      <h3 id="titulo-preparo-gaveta" className="text-sm font-semibold">
        Preparo
      </h3>
      <Botoes ocupado={preparo.isPending} pedir={p.pedir} />
      {campoAberto ? (
        <BlocoDoProcesso p={p} ocupado={preparo.isPending} />
      ) : (
        <button
          type="button"
          className="text-sm font-medium text-(--agenda-destaque) underline-offset-2 hover:underline"
          onClick={() => setCampoAberto(true)}
        >
          Colar trecho do processo
        </button>
      )}
      <Resultado
        a={a}
        preparo={preparo}
        aoTentar={() => preparo.variables !== undefined && preparo.mutate(preparo.variables)}
      />
    </section>
  );
}
