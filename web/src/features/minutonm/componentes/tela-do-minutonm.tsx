import { AvisoDeTerceiros } from "./aviso-de-terceiros";
import { ListaDeMinutas } from "./lista-de-minutas";
import { ModelosDePeca } from "./modelos-de-peca";
import { Timbrado } from "./timbrado";

interface Props {
  admin: boolean;
  aoAbrir: (minutaId: string) => void;
}

// tela do menu Jurídico: minutas do escritório, modelos de peça e timbrado
export function TelaDoMinutoNM({ admin, aoAbrir }: Props) {
  return (
    <main className="max-w-5xl space-y-10 p-4 md:px-10 md:py-8">
      <section aria-labelledby="titulo-minutas" className="space-y-3">
        <h1 id="titulo-minutas" className="text-lg font-semibold">
          MinutoNM
        </h1>
        <AvisoDeTerceiros />
        <ListaDeMinutas aoAbrir={aoAbrir} />
      </section>
      <ModelosDePeca />
      {admin && <Timbrado />}
    </main>
  );
}
