import { ehStatus } from "@/api/erro";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useConversa } from "../../api/conversas";
import { nomeDoContato } from "../../formatacao";
import { CabecalhoDaConversa } from "./cabecalho-da-conversa";
import { Historico } from "./historico";
import { RodapeDaConversa } from "./rodape-da-conversa";

interface Props {
  conversaId: string;
  euId: string;
  aoVoltar: () => void;
}

export function PainelDaConversa({ conversaId, euId, aoVoltar }: Props) {
  const consulta = useConversa(conversaId);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Abrindo a conversa">
        <div className="flex items-center gap-3 border-b bg-painel px-5 py-3">
          <Esqueleto className="size-9 rounded-full" />
          <Esqueleto className="h-4 w-40" />
        </div>
      </Carregando>
    );
  }
  if (consulta.isError) {
    return ehStatus(consulta.error, 404) ? (
      <EstadoVazio titulo="Conversa não encontrada">
        Ela pode ter sido removida ou o link está errado.
      </EstadoVazio>
    ) : (
      <EstadoErro
        mensagem="Não foi possível abrir a conversa."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const conversa = consulta.data;
  return (
    <section
      aria-label={`Conversa com ${nomeDoContato(conversa)}`}
      data-canal={conversa.canal}
      className="flex h-full min-h-0 flex-col"
    >
      <CabecalhoDaConversa conversa={conversa} euId={euId} aoVoltar={aoVoltar} />
      <div className="min-h-0 flex-1 bg-fundo-conversa">
        <Historico key={conversa.id} conversaId={conversa.id} temNaoLidas={conversa.naoLidas > 0} />
      </div>
      <RodapeDaConversa conversa={conversa} euId={euId} />
    </section>
  );
}
