import { AvisoDeTerceiros } from "./aviso-de-terceiros";
import { DocumentosDoProcesso } from "./documentos-do-processo";
import { FormularioDeMinuta } from "./formulario-de-minuta";
import { ListaDeMinutas } from "./lista-de-minutas";

interface Props {
  contatoId: string;
  aoAbrir: (minutaId: string) => void;
}

// aba "MinutoNM" da ficha do cliente: minutas dele, documentos do processo e o pedido
export function MinutasDoCliente({ contatoId, aoAbrir }: Props) {
  return (
    <div className="space-y-8 p-4">
      <section aria-label="Minutas do cliente" className="space-y-3">
        <AvisoDeTerceiros />
        <ListaDeMinutas contatoId={contatoId} aoAbrir={aoAbrir} />
      </section>
      <FormularioDeMinuta contatoId={contatoId} />
      <DocumentosDoProcesso contatoId={contatoId} />
    </div>
  );
}
