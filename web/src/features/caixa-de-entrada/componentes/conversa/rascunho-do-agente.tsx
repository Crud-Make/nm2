import { useId, useState, type FormEvent } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";

import {
  useDescartarRascunho,
  useEditarRascunho,
  useEnviarRascunho,
  useRascunhoDoAgente,
  type RascunhoDoAgente,
} from "../../api/rascunho-do-agente";

const LIMITE_DO_TEXTO = 4096;
const FALHA = "Não foi possível concluir. Tente de novo.";

// 409 traz no title o motivo (já decidido ou janela de 24h fechada)
function mensagemDaFalha(erro: unknown): string {
  if (
    erro instanceof ErroDaApi &&
    erro.status === 409 &&
    erro.titulo !== undefined
  ) {
    return erro.titulo;
  }
  if (erro instanceof ErroDaApi && erro.status === 404)
    return "Este rascunho já foi decidido.";
  return FALHA;
}

// a resposta que o modo assistido segurou; a equipe envia, edita ou descarta (spec 053, cenários 1 a 4)
export function RascunhoDaConversa({ conversaId }: { conversaId: string }) {
  const consulta = useRascunhoDoAgente(conversaId);
  // carregando e sem rascunho não ocupam espaço: a maioria das conversas não tem rascunho
  if (consulta.isPending) {
    return (
      <p role="status" className="sr-only">
        Lendo o rascunho do agente
      </p>
    );
  }
  if (consulta.isError) {
    return (
      <div
        role="alert"
        className="shrink-0 border-b bg-card px-3 py-2 text-sm md:px-5"
      >
        <span className="text-muted-foreground">
          Não foi possível ler o rascunho do agente.{" "}
        </span>
        <button
          type="button"
          onClick={() => void consulta.refetch()}
          className="font-medium text-canal-acento-texto underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
        >
          Tentar de novo
        </button>
      </div>
    );
  }
  if (consulta.data === null) return null;
  return (
    <CartaoDoRascunho
      key={consulta.data.id}
      conversaId={conversaId}
      rascunho={consulta.data}
    />
  );
}

type Modo = "ver" | "editar" | "confirmar-descarte";

function useDecisoes(conversaId: string) {
  const enviar = useEnviarRascunho(conversaId);
  const descartar = useDescartarRascunho(conversaId);
  const editar = useEditarRascunho(conversaId);
  return {
    enviar,
    descartar,
    editar,
    ocupado: enviar.isPending || descartar.isPending || editar.isPending,
    falha: enviar.error ?? descartar.error ?? editar.error,
  };
}

type Decisoes = ReturnType<typeof useDecisoes>;

function CartaoDoRascunho({
  conversaId,
  rascunho,
}: {
  conversaId: string;
  rascunho: RascunhoDoAgente;
}) {
  const [modo, setModo] = useState<Modo>("ver");
  const decisoes = useDecisoes(conversaId);
  const texto = rascunho.textoEditado ?? rascunho.textoOriginal;
  return (
    <section
      aria-label="Rascunho do agente"
      className="shrink-0 border-b bg-card px-3 py-3 md:px-5"
    >
      <p className="text-xs font-medium text-muted-foreground">
        Rascunho do agente{rascunho.textoEditado !== undefined && " (editado)"}{" "}
        — ainda não enviado
      </p>
      {modo === "editar" ? (
        <EdicaoDoRascunho
          inicial={texto}
          salvando={decisoes.editar.isPending}
          aoCancelar={() => setModo("ver")}
          aoSalvar={(novo) =>
            decisoes.editar.mutate(novo, { onSuccess: () => setModo("ver") })
          }
        />
      ) : (
        <>
          <p className="mt-1 text-sm whitespace-pre-wrap">{texto}</p>
          <Acoes modo={modo} decisoes={decisoes} aoMudar={setModo} />
        </>
      )}
      {decisoes.falha !== null && (
        <p role="alert" className="mt-2 text-xs text-destructive">
          {mensagemDaFalha(decisoes.falha)}
        </p>
      )}
    </section>
  );
}

interface PropsDasAcoes {
  modo: Modo;
  decisoes: Decisoes;
  aoMudar: (modo: Modo) => void;
}

function Acoes({ modo, decisoes, aoMudar }: PropsDasAcoes) {
  const { enviar, descartar, ocupado } = decisoes;
  if (modo === "confirmar-descarte") {
    return (
      <div className="mt-2 flex flex-wrap items-center gap-2 text-sm">
        <span>Descartar? O cliente fica sem esta resposta.</span>
        <Button
          variante="contorno"
          className="text-destructive"
          disabled={ocupado}
          onClick={() => descartar.mutate()}
        >
          {descartar.isPending ? "Descartando…" : "Confirmar descarte"}
        </Button>
        <Button
          variante="fantasma"
          disabled={ocupado}
          onClick={() => aoMudar("ver")}
        >
          Manter
        </Button>
      </div>
    );
  }
  return (
    <div className="mt-2 flex flex-wrap gap-2">
      <Button disabled={ocupado} onClick={() => enviar.mutate()}>
        {enviar.isPending ? "Enviando…" : "Enviar"}
      </Button>
      <Button
        variante="contorno"
        disabled={ocupado}
        onClick={() => aoMudar("editar")}
      >
        Editar
      </Button>
      <Button
        variante="fantasma"
        disabled={ocupado}
        onClick={() => aoMudar("confirmar-descarte")}
      >
        Descartar
      </Button>
    </div>
  );
}

interface PropsDaEdicao {
  inicial: string;
  salvando: boolean;
  aoCancelar: () => void;
  aoSalvar: (texto: string) => void;
}

function EdicaoDoRascunho({
  inicial,
  salvando,
  aoCancelar,
  aoSalvar,
}: PropsDaEdicao) {
  const [texto, setTexto] = useState(inicial);
  const idDoCampo = useId();
  const limpo = texto.trim();
  const aoEnviar = (evento: FormEvent) => {
    evento.preventDefault();
    if (limpo !== "") aoSalvar(texto);
  };
  return (
    <form onSubmit={aoEnviar} className="mt-1 space-y-2">
      <label htmlFor={idDoCampo} className="sr-only">
        Texto do rascunho
      </label>
      <textarea
        id={idDoCampo}
        value={texto}
        maxLength={LIMITE_DO_TEXTO}
        rows={4}
        onChange={(evento) => setTexto(evento.target.value)}
        className="w-full rounded-md border bg-background px-3 py-2 text-sm focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
      />
      <div className="flex gap-2">
        <Button type="submit" disabled={salvando || limpo === ""}>
          {salvando ? "Salvando…" : "Salvar texto"}
        </Button>
        <Button variante="fantasma" disabled={salvando} onClick={aoCancelar}>
          Cancelar
        </Button>
      </div>
    </form>
  );
}
