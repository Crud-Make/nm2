import type { UseMutationResult } from "@tanstack/react-query";
import { cn } from "cn";

import { Button } from "@/ui/button";

import { salvarArquivo, type ArquivoBaixado } from "../api/arquivos-do-lote";
import type { LinhaDoLote } from "../api/lotes";
import { mensagemDoErroDoLote } from "./erro-do-lote";

const BOLINHA = "size-2 shrink-0 rounded-full"; // unslop-ignore: ponto de 8px do estado, não botão

const ESTADOS: Record<LinhaDoLote["estado"], { texto: string; ponto: string }> =
  {
    gerando: { texto: "Gerando", ponto: "bg-atencao animate-pulse" },
    pronta: { texto: "Pronta", ponto: "bg-canal-acento" },
    falhou: { texto: "Não gerada", ponto: "bg-destructive" },
    erro: { texto: "Com erro", ponto: "bg-destructive" },
  };

// ponto e texto juntos; com falha ou erro, o motivo logo abaixo
export function EstadoDaLinha({ linha }: { linha: LinhaDoLote }) {
  const ruim = linha.estado === "falhou" || linha.estado === "erro";
  return (
    <div className="space-y-0.5">
      <span
        className={cn(
          "inline-flex items-center gap-2 text-sm whitespace-nowrap",
          ruim && "font-medium text-destructive",
        )}
      >
        <span
          aria-hidden
          className={cn(BOLINHA, ESTADOS[linha.estado].ponto)}
        />
        {ESTADOS[linha.estado].texto}
      </span>
      {ruim && linha.motivo !== undefined && (
        <p className="text-sm text-destructive">{linha.motivo}</p>
      )}
    </div>
  );
}

export function contarLinhas(linhas: LinhaDoLote[]) {
  const prontas = linhas.filter((l) => l.estado === "pronta").length;
  const gerando = linhas.filter((l) => l.estado === "gerando").length;
  return { prontas, gerando, ruins: linhas.length - prontas - gerando };
}

interface PropsDoBaixar<V> {
  baixar: UseMutationResult<ArquivoBaixado, Error, V>;
  valor: V;
  rotulo: string;
  // nome lido pelo leitor de tela quando o rótulo se repete na tabela
  nome?: string;
  desligado?: boolean;
}

// o pedido é compartilhado entre as linhas: só a que pediu mostra "Baixando…" e o erro
export function BotaoDeBaixar<V>({ baixar, valor, ...p }: PropsDoBaixar<V>) {
  const meu = baixar.variables === valor;
  return (
    <span className="inline-flex flex-col items-start gap-1">
      <Button
        variante="contorno"
        className="h-8"
        aria-label={p.nome}
        disabled={p.desligado === true || baixar.isPending}
        onClick={() => baixar.mutate(valor, { onSuccess: salvarArquivo })}
      >
        {baixar.isPending && meu ? "Baixando…" : p.rotulo}
      </Button>
      {baixar.isError && meu && (
        <span role="alert" className="text-sm text-destructive">
          {mensagemDoErroDoLote(
            baixar.error,
            "Não foi possível baixar. Tente de novo.",
          )}
        </span>
      )}
    </span>
  );
}
