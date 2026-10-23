import type { UIEvent } from "react";

import { ehStatus } from "@/api/erro";
import type { ConversaResumo } from "@/api/tipos";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useConversas } from "../../api/conversas";
import type { FiltrosDaCaixa } from "../../busca";
import { ItemDaConversa } from "./item-da-conversa";

interface Props {
  filtros: FiltrosDaCaixa;
  euId: string;
  aoMudar: (mudanca: Partial<FiltrosDaCaixa>) => void;
}

const FOLGA_PARA_CARREGAR = 200;

export function ListaDeConversas({ filtros, euId, aoMudar }: Props) {
  const consulta = useConversas(filtros);
  if (consulta.isPending) return <ListaCarregando />;
  if (consulta.isError) {
    return (
      <ErroDaLista
        erro={consulta.error}
        aoTentar={() => void consulta.refetch()}
        aoLimpar={() => aoMudar({ canal: undefined, naoLidas: undefined })}
      />
    );
  }
  const conversas = consulta.data.pages.flatMap((pagina) => pagina.itens);
  if (conversas.length === 0) return <ListaVazia filtros={filtros} />;
  const { hasNextPage, isFetchingNextPage, fetchNextPage } = consulta;
  return (
    <ItensDaLista
      conversas={conversas}
      filtros={filtros}
      euId={euId}
      aoMudar={aoMudar}
      podeCarregar={hasNextPage && !isFetchingNextPage}
      haMais={hasNextPage}
      carregarMais={() => void fetchNextPage()}
    />
  );
}

interface ItensProps extends Props {
  conversas: ConversaResumo[];
  podeCarregar: boolean;
  haMais: boolean;
  carregarMais: () => void;
}

function ItensDaLista({
  conversas,
  filtros,
  euId,
  aoMudar,
  podeCarregar,
  haMais,
  carregarMais,
}: ItensProps) {
  function aoRolar(evento: UIEvent<HTMLDivElement>) {
    const { scrollTop, scrollHeight, clientHeight } = evento.currentTarget;
    if (podeCarregar && scrollHeight - scrollTop - clientHeight < FOLGA_PARA_CARREGAR)
      carregarMais();
  }
  return (
    <div className="h-full overflow-y-auto" onScroll={aoRolar}>
      <ul className="divide-y divide-border/60">
        {conversas.map((conversa) => (
          <li key={conversa.id}>
            <ItemDaConversa
              conversa={conversa}
              euId={euId}
              aberta={conversa.id === filtros.conversa}
              modoPrecisa={filtros.aba === "precisa"}
              aoAbrir={() => aoMudar({ conversa: conversa.id })}
            />
          </li>
        ))}
      </ul>
      {haMais && <BotaoCarregarMais podeCarregar={podeCarregar} aoPedir={carregarMais} />}
    </div>
  );
}

function BotaoCarregarMais({
  podeCarregar,
  aoPedir,
}: {
  podeCarregar: boolean;
  aoPedir: () => void;
}) {
  return (
    <div className="p-3 text-center">
      <Button variante="fantasma" className="h-8" disabled={!podeCarregar} onClick={aoPedir}>
        {podeCarregar ? "Carregar mais" : "Carregando…"}
      </Button>
    </div>
  );
}

function ListaCarregando() {
  return (
    <Carregando rotulo="Carregando conversas">
      {Array.from({ length: 7 }, (_, i) => (
        <div key={i} className="flex gap-3 px-4 py-3">
          <Esqueleto className="size-11 rounded-full" />
          <div className="flex-1 space-y-2 py-1">
            <Esqueleto className="h-3.5 w-2/5" />
            <Esqueleto className="h-3 w-4/5" />
          </div>
        </div>
      ))}
    </Carregando>
  );
}

interface ErroProps {
  erro: Error;
  aoTentar: () => void;
  aoLimpar: () => void;
}

// 400 é filtro que a API recusou: a saída é voltar à lista sem filtro (spec 003, cenário 6)
function ErroDaLista({ erro, aoTentar, aoLimpar }: ErroProps) {
  if (ehStatus(erro, 400)) {
    return (
      <EstadoErro
        mensagem="Esse filtro não é válido."
        rotuloDaAcao="Ver sem filtro"
        aoTentar={aoLimpar}
      />
    );
  }
  return <EstadoErro mensagem="Não foi possível carregar as conversas." aoTentar={aoTentar} />;
}

function ListaVazia({ filtros }: { filtros: FiltrosDaCaixa }) {
  const filtrada = filtros.canal !== undefined || filtros.naoLidas === 1;
  if (filtrada) {
    return (
      <EstadoVazio titulo="Nada com esse filtro">
        Tire o filtro para ver mais conversas.
      </EstadoVazio>
    );
  }
  if (filtros.aba === "precisa") {
    return (
      <EstadoVazio titulo="Nenhuma conversa precisa de você agora">
        A IA está dando conta. Quando ela pedir ajuda, a conversa aparece aqui.
      </EstadoVazio>
    );
  }
  return (
    <EstadoVazio titulo="Nenhuma conversa ainda">
      Quando um cliente mandar mensagem no WhatsApp ou no Instagram, ela aparece aqui.
    </EstadoVazio>
  );
}
