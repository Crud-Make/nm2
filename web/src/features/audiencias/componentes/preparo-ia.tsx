import { useId } from "react";

import { Button } from "@/ui/button";
import { EstadoErro } from "@/ui/estado";

import { ErroDoPreparo, usePrepararAudiencia, type ModoDoPreparo } from "../api/preparo-ia";
import { CacoPreparando } from "./caco/caco-animado";
import { CabecalhoDoCaco } from "./caco/bloco-do-caco";
import { ASSINATURA, TextoDoCaco } from "./caco/texto-do-caco";

const ROTULO: Record<Exclude<ModoDoPreparo, "livre">, string> = {
  resumo: "Resumo do processo",
  perguntas: "Perguntas para as testemunhas",
};

type Preparo = ReturnType<typeof usePrepararAudiencia>;

// spec 055, parte B, e spec 080: o Caco na página da audiência e no painel; rascunho para revisar, nada é gravado
export function PreparoIa({ audienciaId }: { audienciaId: string }) {
  const titulo = useId();
  const preparo = usePrepararAudiencia(audienciaId);
  const pedir = (modo: ModoDoPreparo) => preparo.mutate({ modo });
  return (
    <section
      aria-labelledby={titulo}
      className="caco space-y-3 rounded-lg border border-(--caco-borda) bg-card px-4 py-4 text-sm"
    >
      <div className="flex flex-wrap items-center justify-between gap-3">
        <CabecalhoDoCaco id={titulo} />
        <div className="flex flex-wrap gap-2">
          {(["resumo", "perguntas"] as const).map((m) => (
            <Button
              key={m}
              variante="contorno"
              className="h-8 border-(--caco-borda) text-(--caco-texto) hover:bg-(--caco-claro)"
              disabled={preparo.isPending}
              onClick={() => pedir(m)}
            >
              {ROTULO[m]}
            </Button>
          ))}
        </div>
      </div>
      <Conteudo preparo={preparo} />
    </section>
  );
}

function Conteudo({ preparo }: { preparo: Preparo }) {
  if (preparo.isPending) return <CacoPreparando modo={preparo.variables?.modo ?? "resumo"} />;
  if (preparo.isError)
    return (
      <EstadoErro
        mensagem={
          preparo.error instanceof ErroDoPreparo
            ? preparo.error.message
            : "Não foi possível falar com o Caco."
        }
        aoTentar={() => preparo.variables !== undefined && preparo.mutate(preparo.variables)}
      />
    );
  if (preparo.data === undefined)
    return (
      <p className="text-(--caco-suave)">
        O Caco lê o que está registrado e monta o resumo do processo ou as perguntas por
        destinatário. Nada é gravado; revise antes de usar.
      </p>
    );
  return (
    <div className="space-y-3 rounded-md border border-(--caco-borda) bg-(--caco-fundo) px-4 py-4">
      <p className="text-xs font-medium text-(--caco-suave)">{ASSINATURA}</p>
      <TextoDoCaco p={preparo.data} />
    </div>
  );
}
