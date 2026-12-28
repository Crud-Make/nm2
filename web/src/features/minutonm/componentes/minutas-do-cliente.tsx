import { AvisoDeFalha, Carregando, Esqueleto } from "@/ui/estado";

import { useMinuta } from "../api/minutas";
import { AvisoDeTerceiros } from "./aviso-de-terceiros";
import { DocumentosDoProcesso } from "./documentos-do-processo";
import { PedirMinuta } from "./pedir-minuta";
import { ListaDeMinutas } from "./lista-de-minutas";

interface Props {
  contatoId: string;
  // ?origem=: veio do "Gerar minuta com esta conversa/análise"
  origemId?: string;
  aoAbrir: (minutaId: string) => void;
}

// /minutonm?contato=: as minutas do cliente, os documentos do processo e o pedido
export function MinutasDoCliente({ contatoId, origemId, aoAbrir }: Props) {
  return (
    <div className="space-y-5 p-4">
      <section aria-label="Minutas do cliente" className="space-y-3">
        <AvisoDeTerceiros />
        <ListaDeMinutas contatoId={contatoId} aoAbrir={aoAbrir} />
      </section>
      {origemId === undefined ? (
        <PedirMinuta contatoId={contatoId} aoAbrir={aoAbrir} />
      ) : (
        <PedidoComOrigem contatoId={contatoId} origemId={origemId} aoAbrir={aoAbrir} />
      )}
      <DocumentosDoProcesso contatoId={contatoId} />
    </div>
  );
}

// a caixa só abre depois de ler a origem, para já vir com os documentos e o modelo dela
function PedidoComOrigem({ contatoId, origemId, aoAbrir }: Required<Props>) {
  const origem = useMinuta(origemId);
  if (origem.isPending) {
    return (
      <Carregando rotulo="Lendo a conversa de origem">
        <Esqueleto className="h-24 w-full max-w-2xl" />
      </Carregando>
    );
  }
  if (origem.isLoadingError) {
    return (
      <div className="space-y-2">
        <p role="alert" className="text-sm text-destructive">
          Não foi possível ler a conversa ou análise de origem. O pedido abaixo sai sem ela.
        </p>
        <PedirMinuta contatoId={contatoId} aoAbrir={aoAbrir} />
      </div>
    );
  }
  return (
    <>
      <AvisoDeFalha consulta={origem} />
      <PedirMinuta key={origemId} contatoId={contatoId} aoAbrir={aoAbrir} origem={origem.data} />
    </>
  );
}
