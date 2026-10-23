import { cn } from "cn";

import type { ConversaResumo } from "@/api/tipos";

import { motivoDoEnvioBloqueado } from "../../regras/janela";
import { acaoDeAtendimento, situacaoDaCaixa } from "../../regras/atendimento";
import { CaixaDeMensagem } from "../caixa-de-mensagem/caixa-de-mensagem";
import type { ArquivoEscolhido } from "../caixa-de-mensagem/use-arquivo-escolhido";
import { BotaoDeAtendimento } from "./botao-de-atendimento";
import { RelogioDaJanela } from "./relogio-da-janela";
import type { Enviar } from "./use-envio-da-conversa";

interface Props {
  conversa: ConversaResumo;
  euId: string;
  enviar: Enviar;
  arquivo: ArquivoEscolhido;
}

function textoDoRodape(conversa: ConversaResumo, euId: string): string {
  if (conversa.atendimento === "ia") return "Atendimento automático cuidando desta conversa";
  if (conversa.atendimento === "aguardando_humano") {
    return conversa.motivo === undefined
      ? "Precisa de você"
      : `Precisa de você: ${conversa.motivo}`;
  }
  const acao = acaoDeAtendimento(conversa, euId);
  return acao.tipo === "com-outro"
    ? `${acao.nome} assumiu esta conversa`
    : "Você assumiu esta conversa";
}

// quem não assumiu vê quem cuida e o Assumir; quem assumiu escreve, se a janela de 24 h estiver aberta
export function RodapeDaConversa({ conversa, euId, enviar, arquivo }: Props) {
  const situacao = situacaoDaCaixa(conversa, euId);
  if (situacao === "sem-assumir") return <RodapeSemAssumir conversa={conversa} euId={euId} />;
  if (situacao === "janela-fechada") {
    return (
      <footer
        role="status"
        className="shrink-0 border-t bg-muted px-5 py-3 text-center text-sm text-texto-2"
      >
        {motivoDoEnvioBloqueado(conversa.janelaAbertaAte)}
      </footer>
    );
  }
  return (
    <footer className="shrink-0 border-t bg-muted px-2 py-1.5">
      {arquivo.recusa !== undefined && (
        <p
          role="alert"
          className="flex items-center justify-between gap-2 px-2 pb-1.5 text-xs text-destructive"
        >
          {arquivo.recusa}
          <button type="button" className="font-medium underline" onClick={arquivo.esquecerRecusa}>
            Fechar
          </button>
        </p>
      )}
      {conversa.canal === "whatsapp" && (
        <RelogioDaJanela janelaAbertaAte={conversa.janelaAbertaAte} />
      )}
      <div className="flex items-end">
        <CaixaDeMensagem
          canal={conversa.canal}
          enviar={enviar}
          escolherArquivo={arquivo.escolher}
        />
      </div>
    </footer>
  );
}

function RodapeSemAssumir({ conversa, euId }: { conversa: ConversaResumo; euId: string }) {
  const pedindoAjuda = conversa.atendimento === "aguardando_humano";
  const podeAssumir = acaoDeAtendimento(conversa, euId).tipo === "assumir";
  return (
    <footer
      className={cn(
        "flex min-h-11 shrink-0 flex-wrap items-center justify-center gap-x-4 gap-y-1 border-t px-5 py-2 text-center text-xs",
        pedindoAjuda
          ? "bg-atencao-fundo font-medium text-atencao"
          : "bg-card text-muted-foreground",
      )}
    >
      {textoDoRodape(conversa, euId)}
      {podeAssumir && <BotaoDeAtendimento conversa={conversa} euId={euId} />}
    </footer>
  );
}
