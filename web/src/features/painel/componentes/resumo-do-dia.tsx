import { Fragment } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useAtualizarResumo, useResumoDoDia, type ResumoDoDia } from "../api/resumo";

// Markdown curto: uma linha por parágrafo, "- " vira item e **x** vira negrito; nada de HTML.
function Negrito({ texto }: { texto: string }) {
  return texto.split(/\*\*(.+?)\*\*/g).map((parte, i) =>
    i % 2 === 1 ? (
      <strong key={i} className="text-foreground">
        {parte}
      </strong>
    ) : (
      <Fragment key={i}>{parte}</Fragment>
    ),
  );
}

function Texto({ texto }: { texto: string }) {
  const linhas = texto
    .split("\n")
    .map((l) => l.trim())
    .filter(Boolean);
  return linhas.map((linha, i) =>
    /^[-*] /.test(linha) ? (
      <p key={i} className="pl-3">
        • <Negrito texto={linha.slice(2)} />
      </p>
    ) : (
      <p key={i} className={i === 0 ? "text-foreground/90" : ""}>
        <Negrito texto={linha.replace(/^#+\s*/, "")} />
      </p>
    ),
  );
}

const NUMEROS: [keyof ResumoDoDia["itens"], string][] = [
  ["audiencias", "audiências"],
  ["prazos", "prazos"],
  ["tarefas", "tarefas"],
  ["movimentacoes", "movimentações"],
  ["conversasAguardando", "conversas aguardando"],
];

const hora = (iso: string) =>
  new Date(iso).toLocaleTimeString("pt-BR", { hour: "2-digit", minute: "2-digit" });

export function ResumoDoDiaCartao() {
  const consulta = useResumoDoDia();
  const atualizar = useAtualizarResumo();
  const dados = consulta.data;
  return (
    <section className="rounded-lg border p-3.5 text-sm" aria-label="Resumo Inteligente do Dia">
      <header className="mb-2 flex items-center gap-3">
        <h2 className="text-xs font-semibold tracking-wider text-primary uppercase">
          Resumo Inteligente do Dia
        </h2>
        {dados !== undefined && (
          <span className="text-xs text-muted-foreground">gerado às {hora(dados.geradoEm)}</span>
        )}
        <Button
          variante="contorno"
          className="ml-auto h-7 px-3 text-xs"
          disabled={atualizar.isPending || consulta.isPending}
          onClick={() => atualizar.mutate()}
        >
          {atualizar.isPending ? "Atualizando…" : "Atualizar"}
        </Button>
      </header>
      {consulta.isPending && (
        <Carregando rotulo="Carregando o resumo do dia">
          <Esqueleto className="h-16" />
        </Carregando>
      )}
      {(consulta.isError || atualizar.isError) && (
        <EstadoErro
          mensagem="O resumo está indisponível agora."
          aoTentar={() => (consulta.isError ? void consulta.refetch() : atualizar.mutate())}
        />
      )}
      {dados !== undefined && !consulta.isError && (
        <div className="space-y-1 text-muted-foreground">
          <Texto texto={dados.texto} />
          <ul className="flex flex-wrap gap-x-4 gap-y-1 pt-2 text-xs">
            {NUMEROS.map(([chave, rotulo]) => (
              <li key={chave}>
                <span className="font-semibold text-foreground tabular-nums">
                  {dados.itens[chave]}
                </span>{" "}
                {rotulo}
              </li>
            ))}
          </ul>
        </div>
      )}
    </section>
  );
}
