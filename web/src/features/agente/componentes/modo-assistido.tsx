import { chaveDoAgente, useModoAssistido, type Agente } from "../api/agentes";
import { mensagemDoErro } from "../formatacao";
import { Chave } from "./chave";

// ligado, o agente escreve e a equipe aprova na conversa antes de sair (spec 053)
export function ModoAssistido({ agente, admin }: { agente: Agente; admin: boolean }) {
  const mudar = useModoAssistido(chaveDoAgente(agente));
  const atual = agente.modoAssistido === true;
  // enquanto salva, mostra o estado pedido; se falhar, volta ao que o servidor tem
  const ligado = mudar.isPending ? mudar.variables : atual;
  const idDoNome = `modo-assistido-${chaveDoAgente(agente)}`;
  return (
    <div className="flex flex-col items-end gap-1">
      <div className="flex items-center gap-3">
        <span id={idDoNome} className="text-sm">
          Modo assistido
        </span>
        <span className="text-sm text-muted-foreground tabular-nums" aria-live="polite">
          {mudar.isPending ? "Salvando…" : ligado ? "Ligado" : "Desligado"}
        </span>
        {admin && (
          <Chave
            ligado={ligado}
            idDoNome={idDoNome}
            bloqueado={mudar.isPending}
            aoTrocar={() => mudar.mutate(!atual)}
          />
        )}
      </div>
      {ligado && (
        <p className="text-xs text-muted-foreground">
          As respostas esperam a equipe enviar na conversa.
        </p>
      )}
      {mudar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {mensagemDoErro(mudar.error, { padrao: "Não foi possível salvar. Tente de novo." })}
        </p>
      )}
    </div>
  );
}
