import { Button } from "@/ui/button";
import { Carregando, EstadoErro } from "@/ui/estado";

import {
  ErroDoPreparo,
  usePrepararAudiencia,
  type ModoDoPreparo,
  type PreparoDaAudiencia,
} from "../api/preparo-ia";

const ROTULO: Record<ModoDoPreparo, string> = {
  resumo: "Resumo do caso",
  perguntas: "Perguntas para a sala",
  livre: "Pedido da equipe",
};

// spec 055, parte B: os dois botões do ProximaAudienciaCard do NM ONE; rascunho para o advogado ler, nada é gravado
export function PreparoIa({ audienciaId }: { audienciaId: string }) {
  const preparo = usePrepararAudiencia(audienciaId);
  const pedir = (modo: ModoDoPreparo) => preparo.mutate({ modo });
  return (
    <section
      aria-labelledby="titulo-preparo"
      className="space-y-3 rounded-md border px-4 py-3 text-sm"
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h3 id="titulo-preparo" className="font-semibold">
          Preparar com IA
        </h3>
        <div className="flex gap-2">
          {(["resumo", "perguntas"] as const).map((m) => (
            <Button
              key={m}
              variante="contorno"
              className="h-8"
              disabled={preparo.isPending}
              onClick={() => pedir(m)}
            >
              {ROTULO[m]}
            </Button>
          ))}
        </div>
      </div>
      <Conteudo preparo={preparo} aoTentar={pedir} />
    </section>
  );
}

function Rascunho({ p }: { p: PreparoDaAudiencia }) {
  return (
    <div className="space-y-3">
      <p className="text-xs text-muted-foreground">
        {ROTULO[p.modo]} gerado por IA, para revisão do advogado
      </p>
      <p className="font-medium">{p.titulo}</p>
      {p.paragrafos.map((t, i) => (
        <p key={i}>{t}</p>
      ))}
      {p.blocos.map((b) => (
        <div key={b.titulo}>
          <p className="text-xs font-medium text-muted-foreground">{b.titulo}</p>
          <ul className="mt-1 list-disc space-y-0.5 pl-5">
            {b.itens.map((t, i) => (
              <li key={i}>{t}</li>
            ))}
          </ul>
        </div>
      ))}
      {p.aviso !== null && <p className="border-t pt-2 text-xs text-muted-foreground">{p.aviso}</p>}
    </div>
  );
}

function Conteudo({
  preparo,
  aoTentar,
}: {
  preparo: ReturnType<typeof usePrepararAudiencia>;
  aoTentar: (modo: ModoDoPreparo) => void;
}) {
  return preparo.isPending ? (
    <Carregando rotulo="Preparando a audiência">
      <p className="text-muted-foreground">
        Lendo a audiência, o processo, o roteiro e as testemunhas…
      </p>
    </Carregando>
  ) : preparo.isError ? (
    <EstadoErro
      mensagem={
        preparo.error instanceof ErroDoPreparo
          ? preparo.error.message
          : "Não foi possível falar com a IA."
      }
      aoTentar={() => preparo.variables !== undefined && aoTentar(preparo.variables.modo)}
    />
  ) : preparo.data === undefined ? (
    <p className="text-muted-foreground">
      A IA lê o que está registrado e monta um rascunho: o resumo do caso ou as perguntas por
      destinatário. Nada é gravado; revise antes de usar.
    </p>
  ) : (
    <Rascunho p={preparo.data} />
  );
}
