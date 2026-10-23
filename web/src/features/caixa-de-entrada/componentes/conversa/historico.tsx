import { useEffect } from "react";

import type { Mensagem } from "@/api/tipos";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useMarcarLida, useMensagens } from "../../api/mensagens";
import { BalaoDeMensagem } from "./balao-de-mensagem";
import { useRolagemDoHistorico } from "./use-rolagem-do-historico";

interface Props {
  conversaId: string;
  temNaoLidas: boolean;
}

export function Historico({ conversaId, temNaoLidas }: Props) {
  const consulta = useMensagens(conversaId);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Carregando mensagens">
        <div className="space-y-3 p-6">
          <Esqueleto className="h-10 w-2/5" />
          <Esqueleto className="ml-auto h-14 w-1/2" />
          <Esqueleto className="h-8 w-1/3" />
        </div>
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as mensagens."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  // as páginas chegam da mais recente para trás; o chat mostra da mais antiga para a mais recente
  const mensagens = consulta.data.pages.flatMap((pagina) => pagina.itens).toReversed();
  if (mensagens.length === 0) return <EstadoVazio titulo="Sem mensagens nesta conversa" />;
  const { hasNextPage, isFetchingNextPage, fetchNextPage } = consulta;
  return (
    <ListaDeMensagens
      conversaId={conversaId}
      temNaoLidas={temNaoLidas}
      mensagens={mensagens}
      haAnteriores={hasNextPage}
      carregando={isFetchingNextPage}
      carregarAnteriores={() => void fetchNextPage()}
    />
  );
}

interface ListaProps extends Props {
  mensagens: Mensagem[];
  haAnteriores: boolean;
  carregando: boolean;
  carregarAnteriores: () => void;
}

function ListaDeMensagens(props: ListaProps) {
  const { conversaId, temNaoLidas, mensagens, haAnteriores, carregando } = props;
  const ultima = mensagens.at(-1);
  const { caixa, aoRolar, pedirAnteriores } = useRolagemDoHistorico({
    primeiraId: mensagens[0]?.id,
    ultimaId: ultima?.id,
    podeCarregar: haAnteriores && !carregando,
    carregarAnteriores: props.carregarAnteriores,
  });
  useMarcarComoLidaAoVer(conversaId, temNaoLidas, ultima?.enviadaEm);

  return (
    <div ref={caixa} onScroll={aoRolar} className="h-full overflow-y-auto px-3 py-4 md:px-8">
      {haAnteriores && <BotaoAnteriores carregando={carregando} aoPedir={pedirAnteriores} />}
      <ol aria-label="Mensagens" className="mx-auto flex max-w-3xl flex-col gap-1.5">
        {mensagens.map((mensagem) => (
          <BalaoDeMensagem key={mensagem.id} mensagem={mensagem} />
        ))}
      </ol>
    </div>
  );
}

function BotaoAnteriores({ carregando, aoPedir }: { carregando: boolean; aoPedir: () => void }) {
  return (
    <div className="mb-3 text-center">
      <Button variante="fantasma" className="h-8" disabled={carregando} onClick={aoPedir}>
        {carregando ? "Carregando…" : "Carregar mensagens anteriores"}
      </Button>
    </div>
  );
}

// vistaAte = enviadaEm da última mostrada; chegou outra depois, a API não zera e a tela pede de novo (cenários 13 e 14)
function useMarcarComoLidaAoVer(
  conversaId: string,
  temNaoLidas: boolean,
  vistaAte: string | undefined,
) {
  const { mutate: marcarLida } = useMarcarLida(conversaId);
  useEffect(() => {
    if (temNaoLidas && vistaAte !== undefined) marcarLida(vistaAte);
  }, [temNaoLidas, vistaAte, marcarLida]);
}
