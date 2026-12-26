import { cn } from "cn";
import { useId, useState } from "react";

import { Button } from "@/ui/button";

import { chaveDoAgente, useSalvarRascunho, type Agente } from "../api/agentes";
import {
  contarCaracteres,
  formatarNumero,
  INSTRUCOES_MAX,
  INSTRUCOES_MIN,
  mensagemDoErro,
  temPalavras,
} from "../formatacao";
import { BotaoPublicar } from "./botao-publicar";
import { PainelDeTeste } from "./painel-de-teste";
import { PalavrasDoPapel } from "./palavras-do-papel";

// parte do rascunho quando há, senão da versão que atende; o pai remonta quando a versão muda
export function EditorDoPapel({ agente }: { agente: Agente }) {
  const base = agente.rascunho ?? agente.publicada;
  const [instrucoes, setInstrucoes] = useState(base.instrucoes);
  const [palavras, setPalavras] = useState(base.palavras);
  const chave = chaveDoAgente(agente);
  const salvar = useSalvarRascunho(chave);
  const alterado =
    instrucoes !== base.instrucoes || palavras.join("\n") !== base.palavras.join("\n");
  const tamanho = contarCaracteres(instrucoes.trim()); // o servidor conta aparado
  const foraDaRegua = tamanho < INSTRUCOES_MIN || tamanho > INSTRUCOES_MAX;
  const comPalavras = temPalavras(agente.papel);

  return (
    <div className="space-y-3">
      <CampoDasInstrucoes
        valor={instrucoes}
        tamanho={tamanho}
        foraDaRegua={foraDaRegua}
        aoMudar={setInstrucoes}
      />
      {comPalavras && (
        <PalavrasDoPapel nicho={agente.palavrasDoNicho} palavras={palavras} aoMudar={setPalavras} />
      )}
      <div className="flex flex-wrap items-start gap-x-4 gap-y-2">
        <div className="space-y-1">
          <Button
            variante="contorno"
            disabled={!alterado || foraDaRegua || salvar.isPending}
            onClick={() => salvar.mutate({ instrucoes, palavras: comPalavras ? palavras : [] })}
          >
            {salvar.isPending ? "Salvando…" : "Salvar rascunho"}
          </Button>
          <SituacaoDoSalvar alterado={alterado} erro={salvar.isError ? salvar.error : null} />
        </div>
        <BotaoPublicar agente={agente} alterado={alterado} />
      </div>
      {comPalavras && <PainelDeTeste papel={chave} temRascunho={agente.rascunho !== undefined} />}
    </div>
  );
}

function SituacaoDoSalvar({ alterado, erro }: { alterado: boolean; erro: Error | null }) {
  if (erro !== null) {
    return (
      <p role="alert" className="text-xs text-destructive">
        {mensagemDoErro(erro, { padrao: "Não foi possível salvar o rascunho. Tente de novo." })}
      </p>
    );
  }
  return (
    <p aria-live="polite" className="text-xs text-muted-foreground">
      {alterado ? "Alterações ainda não salvas" : "Nada a salvar"}
    </p>
  );
}

interface PropsDoCampo {
  valor: string;
  tamanho: number;
  foraDaRegua: boolean;
  aoMudar: (valor: string) => void;
}

function CampoDasInstrucoes({ valor, tamanho, foraDaRegua, aoMudar }: PropsDoCampo) {
  const id = useId();
  const curto = tamanho < INSTRUCOES_MIN;
  return (
    <div className="space-y-1.5">
      <label htmlFor={id} className="text-sm font-medium">
        Instruções
      </label>
      <textarea
        id={id}
        value={valor}
        aria-invalid={foraDaRegua}
        aria-describedby={`${id}-contador`}
        onChange={(evento) => aoMudar(evento.target.value)}
        className="min-h-56 w-full resize-y rounded-lg border border-input bg-card p-3 text-sm leading-relaxed focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none aria-invalid:border-destructive"
      />
      <p
        id={`${id}-contador`}
        className={cn(
          "flex justify-between gap-2 text-xs tabular-nums",
          foraDaRegua ? "text-destructive" : "text-muted-foreground",
        )}
      >
        <span>
          {foraDaRegua &&
            (curto
              ? `Escreva pelo menos ${INSTRUCOES_MIN} caracteres.`
              : `Passou do limite de ${formatarNumero(INSTRUCOES_MAX)} caracteres.`)}
        </span>
        <span>
          {formatarNumero(tamanho)} / {formatarNumero(INSTRUCOES_MAX)}
        </span>
      </p>
    </div>
  );
}
