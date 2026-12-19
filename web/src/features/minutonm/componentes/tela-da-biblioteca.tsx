import { cn } from "cn";
import { useState } from "react";

import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { usePastas, type PastaBiblioteca } from "../api/biblioteca";
import { NovaPasta } from "./nova-pasta";
import { PastaAberta } from "./pasta-aberta";

// aba Biblioteca do MinutoNM: pastas com documentos, peças prontas, modelos, prompts e legislação
// que o "@" da caixa põe no pedido (spec 056, item 21)
export function TelaDaBiblioteca() {
  const consulta = usePastas();
  const [abertaId, setAbertaId] = useState<string | null>(null);
  return (
    <section aria-labelledby="titulo-biblioteca" className="space-y-3">
      <h2 id="titulo-biblioteca" className="text-base font-semibold">
        Biblioteca
      </h2>
      {consulta.isPending && (
        <Carregando rotulo="Lendo a Biblioteca">
          <Esqueleto className="h-24 w-full" />
        </Carregando>
      )}
      {consulta.isError && (
        <EstadoErro
          mensagem="Não foi possível ler a Biblioteca."
          aoTentar={() => void consulta.refetch()}
        />
      )}
      {consulta.isSuccess && (
        <Pastas
          pastas={consulta.data}
          abertaId={abertaId}
          aoAbrir={setAbertaId}
        />
      )}
    </section>
  );
}

interface PropsDasPastas {
  pastas: PastaBiblioteca[];
  abertaId: string | null;
  aoAbrir: (id: string | null) => void;
}

function Pastas({ pastas, abertaId, aoAbrir }: PropsDasPastas) {
  const aberta = pastas.find((p) => p.id === abertaId);
  return (
    <div className="flex flex-col gap-6 md:flex-row">
      <nav aria-label="Pastas" className="space-y-3 md:w-64 md:shrink-0">
        <NovaPasta rotulo="Nova pasta" aoCriar={aoAbrir} />
        {pastas.length === 0 ? (
          <EstadoVazio titulo="Nenhuma pasta na Biblioteca">
            Crie uma pasta para guardar documentos, peças prontas, modelos,
            prompts e artigos.
          </EstadoVazio>
        ) : (
          <ArvoreDePastas
            pastas={pastas}
            abertaId={abertaId}
            aoAbrir={aoAbrir}
          />
        )}
      </nav>
      <div className="min-w-0 flex-1">
        {aberta === undefined ? (
          pastas.length > 0 && (
            <p className="text-sm text-muted-foreground">
              Abra uma pasta para ver os itens.
            </p>
          )
        ) : (
          <PastaAberta
            key={aberta.id}
            pasta={aberta}
            aoAbrir={aoAbrir}
            aoApagar={() => aoAbrir(aberta.paiId ?? null)}
          />
        )}
      </div>
    </div>
  );
}

// subpasta abaixo da mãe, com recuo; pasta cuja mãe não é visível fica na raiz
function emOrdem(
  pastas: PastaBiblioteca[],
): { pasta: PastaBiblioteca; nivel: number }[] {
  const ids = new Set(pastas.map((p) => p.id));
  const filhas = (paiId: string | undefined) =>
    pastas
      .filter((p) =>
        paiId === undefined
          ? p.paiId === undefined || !ids.has(p.paiId)
          : p.paiId === paiId,
      )
      .sort((a, b) => a.nome.localeCompare(b.nome, "pt-BR"));
  const descer = (
    paiId: string | undefined,
    nivel: number,
  ): { pasta: PastaBiblioteca; nivel: number }[] =>
    filhas(paiId).flatMap((pasta) => [
      { pasta, nivel },
      ...descer(pasta.id, nivel + 1),
    ]);
  return descer(undefined, 0);
}

function ArvoreDePastas({ pastas, abertaId, aoAbrir }: PropsDasPastas) {
  return (
    <ul className="space-y-0.5">
      {emOrdem(pastas).map(({ pasta, nivel }) => (
        <li key={pasta.id}>
          <button
            type="button"
            aria-current={pasta.id === abertaId ? "true" : undefined}
            style={{ paddingLeft: `${8 + nivel * 16}px` }}
            className={cn(
              "w-full truncate rounded-md py-1.5 pr-2 text-left text-sm hover:bg-pairar",
              pasta.id === abertaId && "bg-muted font-medium",
            )}
            onClick={() => aoAbrir(pasta.id)}
          >
            {pasta.nome}
            {!pasta.meu && (
              <span className="text-muted-foreground"> · compartilhada</span>
            )}
          </button>
        </li>
      ))}
    </ul>
  );
}
