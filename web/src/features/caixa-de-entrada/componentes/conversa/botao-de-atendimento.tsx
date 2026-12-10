import { ErroDaApi } from "@/api/erro";
import type { ConversaResumo } from "@/api/tipos";
import { Button } from "@/ui/button";

import { useAssumir, useDevolver } from "../../api/atendimento";
import { acaoDeAtendimento } from "../../regras/atendimento";

interface Props {
  conversa: ConversaResumo;
  euId: string;
}

function mensagemDeErro(erro: Error): string {
  if (erro instanceof ErroDaApi && erro.status === 409) {
    return erro.titulo ?? "Outra pessoa já assumiu esta conversa.";
  }
  return "Não deu certo. Tente de novo.";
}

export function BotaoDeAtendimento({ conversa, euId }: Props) {
  const assumir = useAssumir(conversa.id);
  const devolver = useDevolver(conversa.id);
  const acao = acaoDeAtendimento(conversa, euId);
  const mutacao = acao.tipo === "devolver" ? devolver : assumir;
  const erro = assumir.error ?? devolver.error;

  return (
    <div className="flex shrink-0 flex-col items-end gap-1">
      {acao.tipo === "com-outro" ? (
        <p className="text-xs text-muted-foreground">{acao.nome} assumiu</p>
      ) : (
        <Button
          variante={acao.tipo === "assumir" ? "padrao" : "contorno"}
          className="h-8 px-3.5 font-semibold"
          disabled={mutacao.isPending}
          onClick={() => mutacao.mutate()}
        >
          {acao.tipo === "assumir" ? "Assumir" : "Devolver ao automático"}
        </Button>
      )}
      {erro !== null && (
        <p
          role="alert"
          className="max-w-48 text-right text-xs text-destructive"
        >
          {mensagemDeErro(erro)}
        </p>
      )}
    </div>
  );
}
