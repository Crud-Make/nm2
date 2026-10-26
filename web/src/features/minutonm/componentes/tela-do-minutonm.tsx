import { useState } from "react";

import { AvisoDeTerceiros } from "./aviso-de-terceiros";
import { ListaDeMinutas } from "./lista-de-minutas";
import { MeuEstilo } from "./meu-estilo";
import { ModelosDePeca } from "./modelos-de-peca";
import { Orientacoes } from "./orientacoes";
import { PedirLote } from "./pedir-lote";
import { TelaDoLote } from "./tela-do-lote";
import { Timbrado } from "./timbrado";

interface Props {
  admin: boolean;
  aoAbrir: (minutaId: string) => void;
}

// tela do menu Jurídico: minutas, lote, estilo, orientações, modelos e timbrado
export function TelaDoMinutoNM({ admin, aoAbrir }: Props) {
  const [loteId, setLoteId] = useState<string | null>(null);
  if (loteId !== null) {
    return (
      <main className="max-w-5xl p-4 md:px-10 md:py-8">
        <TelaDoLote loteId={loteId} aoAbrir={aoAbrir} aoVoltar={() => setLoteId(null)} />
      </main>
    );
  }
  return (
    <main className="max-w-5xl space-y-10 p-4 md:px-10 md:py-8">
      <section aria-labelledby="titulo-minutas" className="space-y-3">
        <h1 id="titulo-minutas" className="text-lg font-semibold">
          MinutoNM
        </h1>
        <AvisoDeTerceiros />
        <ListaDeMinutas aoAbrir={aoAbrir} aoAbrirLote={setLoteId} />
      </section>
      <PedirLote aoCriar={setLoteId} />
      <MeuEstilo />
      <Orientacoes />
      <ModelosDePeca />
      {admin && <Timbrado />}
    </main>
  );
}
