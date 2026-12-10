import { Fragment, useEffect } from "react";

import type { ConversaResumo, Mensagem, Nota } from "@/api/tipos";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useMarcarLida, useMensagens } from "../../api/mensagens";
import { useNotas } from "../../api/notas";
import { rotuloDoDia } from "../../formatacao";
import { organizarHistorico } from "../../regras/agrupamento";
import { intercalarNotas } from "../../regras/intercalar";
import { ultimaFalaDoCliente } from "../../regras/passagem";
import { BalaoDeMensagem } from "./balao-de-mensagem";
import { CartaoDaPassagem } from "./cartao-da-passagem";
import { NotaNoHistorico } from "./nota-no-historico";
import type { EnvioDaConversa } from "./use-envio-da-conversa";
import { useRolagemDoHistorico } from "./use-rolagem-do-historico";

interface Props {
  conversa: ConversaResumo;
  euId: string;
  temNaoLidas: boolean;
  envio: Pick<EnvioDaConversa, "otimistas" | "tentarDeNovo">;
}

export function Historico({ conversa, euId, temNaoLidas, envio }: Props) {
  const consulta = useMensagens(conversa.id);
  const notas = useNotas(conversa.id).data ?? [];
  if (consulta.isPending) {
    return <EsqueletoDoHistorico />;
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
  const recebidas = consulta.data.pages
    .flatMap((pagina) => pagina.itens)
    .toReversed();
  const mensagens = [...recebidas, ...envio.otimistas];
  if (
    mensagens.length === 0 &&
    notas.length === 0 &&
    conversa.atendimento !== "aguardando_humano"
  )
    return <EstadoVazio titulo="Sem mensagens nesta conversa" />;
  const { hasNextPage, isFetchingNextPage, fetchNextPage } = consulta;
  return (
    <ListaDeMensagens
      conversa={conversa}
      euId={euId}
      notas={notas}
      temNaoLidas={temNaoLidas}
      envio={envio}
      mensagens={mensagens}
      haAnteriores={hasNextPage}
      carregando={isFetchingNextPage}
      carregarAnteriores={() => void fetchNextPage()}
    />
  );
}

function EsqueletoDoHistorico() {
  return (
    <Carregando rotulo="Carregando mensagens">
      <div className="mx-auto max-w-190 space-y-2 p-6">
        <Esqueleto className="h-10 w-2/5 rounded-[18px]" />
        <Esqueleto className="ml-auto h-14 w-1/2 rounded-[18px]" />
        <Esqueleto className="h-8 w-1/3 rounded-[18px]" />
      </div>
    </Carregando>
  );
}

interface ListaProps extends Props {
  notas: Nota[];
  mensagens: Mensagem[];
  haAnteriores: boolean;
  carregando: boolean;
  carregarAnteriores: () => void;
}

function ListaDeMensagens(props: ListaProps) {
  const {
    conversa,
    euId,
    notas,
    temNaoLidas,
    envio,
    mensagens,
    haAnteriores,
    carregando,
  } = props;
  const ultima = mensagens.at(-1);
  const { caixa, aoRolar, pedirAnteriores } = useRolagemDoHistorico({
    primeiraId: mensagens[0]?.id,
    ultimaId: ultima?.id,
    podeCarregar: haAnteriores && !carregando,
    carregarAnteriores: props.carregarAnteriores,
  });
  useMarcarComoLidaAoVer(conversa.id, temNaoLidas, ultima?.enviadaEm);

  return (
    <div
      ref={caixa}
      onScroll={aoRolar}
      className="h-full overflow-y-auto px-3 pt-2 pb-6 md:px-6"
    >
      {haAnteriores && (
        <BotaoAnteriores carregando={carregando} aoPedir={pedirAnteriores} />
      )}
      <CartaoDaPassagem
        conversa={conversa}
        euId={euId}
        ultimaFala={ultimaFalaDoCliente(mensagens)}
      />
      <ol aria-label="Mensagens" className="mx-auto flex max-w-190 flex-col">
        {intercalarNotas(organizarHistorico(mensagens), notas).map((item) =>
          item.tipo === "nota" ? (
            <NotaNoHistorico key={item.nota.id} nota={item.nota} />
          ) : (
            <Fragment key={item.linha.mensagem.id}>
              {item.linha.abreODia && (
                <SeparadorDoDia iso={item.linha.mensagem.enviadaEm} />
              )}
              <BalaoDeMensagem
                linha={item.linha}
                aoTentarDeNovo={envio.tentarDeNovo(item.linha.mensagem)}
              />
            </Fragment>
          ),
        )}
      </ol>
    </div>
  );
}

function SeparadorDoDia({ iso }: { iso: string }) {
  return (
    <li className="sticky top-2 z-10 mt-4 flex justify-center first:mt-2">
      <span className="rounded-full bg-card px-3 py-1 text-xs font-medium text-texto-2 shadow-bolha first-letter:uppercase">
        {rotuloDoDia(iso)}
      </span>
    </li>
  );
}

function BotaoAnteriores({
  carregando,
  aoPedir,
}: {
  carregando: boolean;
  aoPedir: () => void;
}) {
  return (
    <div className="mb-3 text-center">
      <Button
        variante="fantasma"
        className="h-8"
        disabled={carregando}
        onClick={aoPedir}
      >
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
