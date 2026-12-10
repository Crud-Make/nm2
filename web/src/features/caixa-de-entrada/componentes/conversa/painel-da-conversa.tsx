import type { ComponentProps, ReactNode } from "react";

import { ehStatus } from "@/api/erro";
import { CardDaReuniao } from "@/features/agenda";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useConversa } from "../../api/conversas";
import { nomeDoContato } from "../../formatacao";
import type { ConversaResumo } from "@/api/tipos";

import { PreviaDeMidia } from "../caixa-de-mensagem/previa-de-midia";
import { useArquivoEscolhido } from "../caixa-de-mensagem/use-arquivo-escolhido";
import { ZonaDeSoltar } from "../caixa-de-mensagem/zona-de-soltar";
import { situacaoDaCaixa } from "../../regras/atendimento";
import { CampoDeNota } from "./campo-de-nota";
import { CabecalhoDaConversa } from "./cabecalho-da-conversa";
import { Historico } from "./historico";
import { RascunhoDaConversa } from "./rascunho-do-agente";
import { ConsultaDaConversa } from "./consulta-da-conversa";
import { ResumoDaConversa } from "./resumo-da-conversa";
import { RetornoDaConversa } from "./retorno-da-conversa";
import { RodapeDaConversa } from "./rodape-da-conversa";
import { useEnvioDaConversa } from "./use-envio-da-conversa";

interface Props {
  conversaId: string;
  euId: string;
  euNome: string;
  admin: boolean;
  aoVoltar: () => void;
  faixa?: ReactNode;
}

export function PainelDaConversa({
  conversaId,
  euId,
  euNome,
  admin,
  aoVoltar,
  faixa,
}: Props) {
  const consulta = useConversa(conversaId);
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Abrindo a conversa">
        <div className="flex h-16 items-center gap-3 border-b bg-card px-5">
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
  return (
    <ConversaAberta
      conversa={consulta.data}
      euId={euId}
      euNome={euNome}
      admin={admin}
      aoVoltar={aoVoltar}
      faixa={faixa}
    />
  );
}

function ConversaAberta({
  conversa,
  euId,
  euNome,
  admin,
  aoVoltar,
  faixa,
}: Omit<Props, "conversaId"> & { conversa: ConversaResumo }) {
  const envio = useEnvioDaConversa(
    conversa.id,
    euNome,
    conversa.clienteBloqueado === true,
  );
  const arquivo = useArquivoEscolhido(conversa.canal, envio.enviar);
  return (
    <section
      aria-label={`Conversa com ${nomeDoContato(conversa)}`}
      className="relative flex h-full min-h-0 flex-col"
    >
      <CabecalhoDaConversa
        conversa={conversa}
        euId={euId}
        admin={admin}
        aoVoltar={aoVoltar}
      />
      {faixa}
      <CardDaReuniao conversaId={conversa.id} />
      <ResumoDaConversa conversaId={conversa.id} />
      <RetornoDaConversa conversaId={conversa.id} />
      <ConsultaDaConversa conversaId={conversa.id} />
      <RascunhoDaConversa conversaId={conversa.id} />
      <ZonaDeSoltar
        ativa={situacaoDaCaixa(conversa, euId) === "escrever"}
        aoSoltar={arquivo.escolher}
      >
        <div className="min-h-0 flex-1 bg-[var(--canal-fundo-chat)]">
          <HistoricoDaConversa conversa={conversa} euId={euId} envio={envio} />
        </div>
        <CampoDeNota conversaId={conversa.id} />
        <RodapeDaConversa
          conversa={conversa}
          euId={euId}
          envio={envio}
          arquivo={arquivo}
        />
      </ZonaDeSoltar>
      <PreviaAberta canal={conversa.canal} arquivo={arquivo} />
    </section>
  );
}

function PreviaAberta({
  canal,
  arquivo,
}: {
  canal: ConversaResumo["canal"];
  arquivo: ReturnType<typeof useArquivoEscolhido>;
}) {
  if (arquivo.previa === null) return null;
  return (
    <PreviaDeMidia
      canal={canal}
      previa={arquivo.previa}
      aoFechar={arquivo.fecharPrevia}
    />
  );
}

function HistoricoDaConversa({
  conversa,
  euId,
  envio,
}: Pick<ComponentProps<typeof Historico>, "conversa" | "euId" | "envio">) {
  return (
    <Historico
      key={conversa.id}
      conversa={conversa}
      euId={euId}
      temNaoLidas={conversa.naoLidas > 0}
      envio={envio}
    />
  );
}
