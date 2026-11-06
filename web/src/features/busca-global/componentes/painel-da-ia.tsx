import { useState } from "react";

import { Button } from "@/ui/button";
import { Esqueleto } from "@/ui/estado";

import { ErroDaIA, type Investigacao, type ResultadoDaBusca, useInvestigacao } from "../api/busca";
import { mensagemDoMotivo } from "../rotulos";
import { ListaDeResultados } from "./lista-de-resultados";

interface Props {
  perguntaInicial: string;
  aoAbrir: (r: ResultadoDaBusca) => void;
}

// a investigação com IA (PesquisaComIA.tsx do NM ONE): pergunta no Enter, conversa de até 3 perguntas
export function PainelDaIA({ perguntaInicial, aoAbrir }: Props) {
  const [pergunta, setPergunta] = useState(perguntaInicial);
  const [feitas, setFeitas] = useState<Investigacao[]>([]);
  const investigar = useInvestigacao();
  const ultima = feitas.at(-1);

  const enviar = (texto: string) => {
    if (texto.trim().length < 2 || investigar.isPending) return;
    investigar.mutate(
      { pergunta: texto.trim(), anteriores: feitas },
      { onSuccess: (inv) => setFeitas((atual) => [...atual, inv]) },
    );
    setPergunta("");
  };

  return (
    <div className="flex flex-col gap-3">
      <form onSubmit={(e) => (e.preventDefault(), enviar(pergunta))} className="flex gap-2">
        <input
          value={pergunta}
          onChange={(e) => setPergunta(e.target.value)}
          maxLength={600}
          placeholder="Pergunte do jeito que fala: quem reclamou da perícia?"
          aria-label="Pergunta para a IA"
          className="h-8 min-w-0 flex-1 rounded-md border bg-background px-2 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring"
        />
        <Button type="submit" className="h-8" disabled={investigar.isPending}>
          Investigar
        </Button>
      </form>
      <EstadoDaIA pendente={investigar.isPending} erro={investigar.error} />
      {ultima && !investigar.isPending && (
        <RespostaDaIA inv={ultima} aoSugerir={enviar} aoAbrir={aoAbrir} />
      )}
    </div>
  );
}

interface RespostaProps {
  inv: Investigacao;
  aoSugerir: (s: string) => void;
  aoAbrir: (r: ResultadoDaBusca) => void;
}

function RespostaDaIA({ inv, aoSugerir, aoAbrir }: RespostaProps) {
  return (
    <div className="flex flex-col gap-2">
      <p className="text-xs text-muted-foreground">{inv.pergunta}</p>
      <p className="text-sm whitespace-pre-line">{inv.resposta}</p>
      {inv.naoEncontrei && (
        <p className="text-xs text-muted-foreground">Não encontrei: {inv.naoEncontrei}</p>
      )}
      {inv.buscarTambem.length > 0 && (
        <div className="flex flex-wrap gap-1">
          {inv.buscarTambem.map((s) => (
            <Button
              key={s}
              variante="contorno"
              className="h-7 text-xs"
              onClick={() => aoSugerir(s)}
            >
              {s}
            </Button>
          ))}
        </div>
      )}
      <ListaDeResultados resultados={inv.resultados} aoAbrir={aoAbrir} />
    </div>
  );
}

function EstadoDaIA({ pendente, erro }: { pendente: boolean; erro: Error | null }) {
  if (pendente) {
    return (
      <div role="status" aria-label="Investigando" className="flex flex-col gap-2">
        <Esqueleto className="h-4 w-3/4" />
        <Esqueleto className="h-4 w-1/2" />
      </div>
    );
  }
  if (!erro) return null;
  return (
    <p role="alert" className="text-sm text-destructive">
      {erro instanceof ErroDaIA
        ? mensagemDoMotivo(erro.motivo)
        : "A pesquisa com IA falhou. Tente de novo em alguns segundos."}
    </p>
  );
}
