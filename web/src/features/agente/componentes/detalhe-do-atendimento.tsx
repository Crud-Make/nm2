import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  useAtendimento,
  type AtendimentoDetalhe,
  type MensagemDoAtendimento,
} from "../api/atendimentos";
import { formatarDataHora } from "../formatacao";
import { nomeDaFerramenta, nomeDoVeto, RESULTADOS, rotuloDoTipo } from "../textos-dos-atendimentos";
import { VersaoDasInstrucoes } from "./versao-das-instrucoes";

// um atendimento, na ordem em que aconteceu (spec 024, cenários 5-7 e 12)
export function DetalheDoAtendimento({ id, aoVoltar }: { id: string; aoVoltar: () => void }) {
  const consulta = useAtendimento(id);
  return (
    <section aria-label="Atendimento" className="space-y-4">
      <Button variante="fantasma" className="-ml-3" onClick={aoVoltar}>
        Voltar à lista
      </Button>
      {consulta.isPending ? (
        <Carregando rotulo="Lendo o atendimento">
          <Esqueleto className="h-48 w-full" />
        </Carregando>
      ) : consulta.isError ? (
        ehStatus(consulta.error, 404) ? (
          <EstadoVazio titulo="Atendimento não encontrado neste escritório" />
        ) : (
          <EstadoErro
            mensagem="Não foi possível ler o atendimento."
            aoTentar={() => void consulta.refetch()}
          />
        )
      ) : (
        <Conteudo atendimento={consulta.data} />
      )}
    </section>
  );
}

function Conteudo({ atendimento }: { atendimento: AtendimentoDetalhe }) {
  const { resultado, motivo } = atendimento;
  return (
    <div className="space-y-4">
      <Cabecalho atendimento={atendimento} />
      {resultado === "passou" && motivo !== "" && (
        <p className="border-l-2 border-foreground pl-3 text-sm">
          <span className="font-medium">Passou ao advogado porque:</span> {motivo}
        </p>
      )}
      <Mensagens
        titulo="O cliente escreveu"
        vazio="Nenhuma mensagem do cliente registrada."
        mensagens={atendimento.mensagensDoCliente}
      />
      <Mensagens
        titulo="O agente enviou"
        vazio="Nenhuma mensagem saiu ao cliente neste atendimento."
        mensagens={atendimento.mensagensDoAgente}
      />
      <Lista titulo="Ferramentas usadas" itens={atendimento.ferramentas.map(nomeDaFerramenta)} />
      <Lista titulo="Barrado antes de sair" itens={atendimento.vetos.map(nomeDoVeto)} numerada />
      <div className="space-y-1">
        <h3 className="text-sm font-medium">Resultado</h3>
        <p className="text-sm text-texto-2">
          {RESULTADOS[resultado]}
          {resultado !== "passou" && motivo !== "" && ` · ${motivo}`}
        </p>
      </div>
      <a
        href={`/caixa?conversa=${atendimento.conversaId}`}
        className="inline-flex h-8 items-center rounded-lg border px-3 text-sm font-medium hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
      >
        Abrir a conversa
      </a>
    </div>
  );
}

function Cabecalho({ atendimento }: { atendimento: AtendimentoDetalhe }) {
  const [versaoAberta, setVersaoAberta] = useState(false);
  const { versao, terminadoEm } = atendimento;
  return (
    <div className="space-y-2">
      <h2 className="text-[15px] font-semibold">{atendimento.contato}</h2>
      <p className="text-sm text-muted-foreground tabular-nums">
        {formatarDataHora(atendimento.iniciadoEm)}
        {terminadoEm === undefined
          ? " · em andamento"
          : ` até ${formatarDataHora(terminadoEm).slice(-5)}`}
        {" · "}
        {versao === undefined ? (
          "versão não registrada"
        ) : (
          <button
            type="button"
            aria-expanded={versaoAberta}
            className="font-medium text-foreground underline underline-offset-2"
            onClick={() => setVersaoAberta((aberta) => !aberta)}
          >
            Versão {versao} das instruções
          </button>
        )}
      </p>
      {versao !== undefined && versaoAberta && (
        <VersaoDasInstrucoes papel="atendimento" numero={versao} />
      )}
    </div>
  );
}

function Mensagens(props: { titulo: string; vazio: string; mensagens: MensagemDoAtendimento[] }) {
  return (
    <div className="space-y-2">
      <h3 className="text-sm font-medium">{props.titulo}</h3>
      {props.mensagens.length === 0 ? (
        <p className="text-sm text-muted-foreground">{props.vazio}</p>
      ) : (
        <ol className="space-y-2">
          {props.mensagens.map((mensagem, i) => (
            // a ordem é a do envio e o atendimento não muda depois de lido
            <li key={i} className="max-w-prose space-y-0.5 rounded-lg border px-3 py-2 text-sm">
              <p className="whitespace-pre-wrap">
                {mensagem.texto !== "" ? mensagem.texto : rotuloDoTipo(mensagem.tipo)}
              </p>
              <p className="text-xs text-muted-foreground tabular-nums">
                {formatarDataHora(mensagem.em).slice(-5)}
              </p>
            </li>
          ))}
        </ol>
      )}
    </div>
  );
}

function Lista({
  titulo,
  itens,
  numerada,
}: {
  titulo: string;
  itens: string[];
  numerada?: boolean;
}) {
  if (itens.length === 0) return null;
  const Tag = numerada === true ? "ol" : "ul";
  return (
    <div className="space-y-1">
      <h3 className="text-sm font-medium">{titulo}</h3>
      <Tag
        className={`${numerada === true ? "list-decimal" : "list-disc"} space-y-0.5 pl-5 text-sm text-texto-2`}
      >
        {itens.map((item, i) => (
          // o mesmo veto ou ferramenta pode se repetir; a posição é a identidade
          <li key={`${i}-${item}`}>{item}</li>
        ))}
      </Tag>
    </div>
  );
}
