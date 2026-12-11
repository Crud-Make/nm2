import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useApagarPrompt, usePrompts, type PromptMinuta } from "../api/prompts";
import { NOMES_DO_MODO } from "../formatacao";
import { mensagemDoPrompt, NOMES_DO_ESCOPO } from "../formatacao-da-biblioteca";
import { FormularioDoPrompt } from "./formulario-do-prompt";

type Tela = { tipo: "lista" } | { tipo: "formulario"; prompt?: PromptMinuta };

// aba Prompts do MinutoNM: os que o "/" da caixa lista (spec 056, item 20)
export function TelaDePrompts({ gestor }: { gestor: boolean }) {
  const [tela, setTela] = useState<Tela>({ tipo: "lista" });
  const titulo =
    tela.tipo === "lista"
      ? "Prompts"
      : tela.prompt === undefined
        ? "Novo prompt"
        : "Editar prompt";
  return (
    <section aria-labelledby="titulo-prompts" className="space-y-3">
      <h2 id="titulo-prompts" className="text-base font-semibold">
        {titulo}
      </h2>
      {tela.tipo === "lista" ? (
        <ListaDePrompts
          aoCriar={() => setTela({ tipo: "formulario" })}
          aoEditar={(prompt) => setTela({ tipo: "formulario", prompt })}
        />
      ) : (
        <FormularioDoPrompt
          prompt={tela.prompt}
          gestor={gestor}
          aoTerminar={() => setTela({ tipo: "lista" })}
        />
      )}
    </section>
  );
}

interface PropsDaLista {
  aoCriar: () => void;
  aoEditar: (prompt: PromptMinuta) => void;
}

function ListaDePrompts({ aoCriar, aoEditar }: PropsDaLista) {
  const consulta = usePrompts();
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo os prompts">
        <Esqueleto className="h-12 w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler os prompts."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  return (
    <div className="space-y-3">
      <Button onClick={aoCriar}>Novo prompt</Button>
      {consulta.data.length === 0 ? (
        <EstadoVazio titulo="Nenhum prompt salvo">
          Crie um prompt aqui ou use "Salvar como prompt" no pedido de minuta.
          Depois, "/" na instrução põe o texto.
        </EstadoVazio>
      ) : (
        <ul className="divide-y border-y">
          {consulta.data.map((p) => (
            <LinhaDoPrompt key={p.id} prompt={p} aoEditar={() => aoEditar(p)} />
          ))}
        </ul>
      )}
    </div>
  );
}

// só quem pode (o dono; no do escritório, o gestor) vê Editar e Apagar
function LinhaDoPrompt({
  prompt,
  aoEditar,
}: {
  prompt: PromptMinuta;
  aoEditar: () => void;
}) {
  const apagar = useApagarPrompt();
  return (
    <li className="flex flex-wrap items-baseline gap-x-6 gap-y-1 py-2">
      <div className="min-w-0 flex-1">
        <p className="truncate text-sm font-medium">{prompt.nome}</p>
        <p className="truncate text-sm text-muted-foreground">{prompt.texto}</p>
      </div>
      <p className="text-sm text-muted-foreground">
        {NOMES_DO_MODO[prompt.modo]} · {NOMES_DO_ESCOPO[prompt.escopo]}
      </p>
      {prompt.meu && (
        <div className="flex gap-2">
          <Button variante="contorno" className="h-8" onClick={aoEditar}>
            Editar
          </Button>
          <Button
            variante="fantasma"
            className="h-8"
            disabled={apagar.isPending}
            aria-label={`Apagar ${prompt.nome}`}
            onClick={() => apagar.mutate(prompt.id)}
          >
            Apagar
          </Button>
        </div>
      )}
      {apagar.isError && (
        <p role="alert" className="w-full text-sm text-destructive">
          {mensagemDoPrompt(apagar.error, "apagar")}
        </p>
      )}
    </li>
  );
}
