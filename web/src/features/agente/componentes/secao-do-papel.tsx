import { chaveDoAgente, type Agente } from "../api/agentes";
import { temPalavras } from "../formatacao";
import { EditorDoPapel } from "./editor-do-papel";
import { HistoricoDoPapel } from "./historico-do-papel";
import { LinhaDoPapel } from "./linha-do-papel";
import { PalavrasDoPapel } from "./palavras-do-papel";

// um papel: ligar, instruções, palavras e histórico; o atendente só vê o que atende agora
interface Props {
  agente: Agente;
  admin: boolean;
  // o Aviso ao cliente com o Leitor de movimentações desligado
  semLeitor: boolean;
}

export function SecaoDoPapel({ agente, admin, semLeitor }: Props) {
  // publicar, reverter ou outro admin salvando trocam a base: o editor recomeça dela
  const versaoDaBase = `${agente.versaoPublicada}-${agente.rascunho?.numero ?? "sem"}`;
  return (
    <li className="min-w-0 space-y-3 rounded-lg border bg-card p-3">
      <LinhaDoPapel agente={agente} admin={admin} semLeitor={semLeitor} />
      {admin ? (
        <EditorDoPapel key={versaoDaBase} agente={agente} />
      ) : (
        <VisaoDoPapel agente={agente} />
      )}
      <HistoricoDoPapel papel={chaveDoAgente(agente)} admin={admin} />
    </li>
  );
}

function VisaoDoPapel({ agente }: { agente: Agente }) {
  const { publicada } = agente;
  return (
    <div className="space-y-3">
      <div className="space-y-1.5">
        <h3 className="text-sm font-medium">Instruções que atendem agora</h3>
        <p className="max-h-56 overflow-y-auto rounded-md bg-muted p-2.5 text-sm whitespace-pre-wrap">
          {publicada.instrucoes}
        </p>
      </div>
      {temPalavras(agente.papel) && (
        <PalavrasDoPapel nicho={agente.palavrasDoNicho} palavras={publicada.palavras} />
      )}
    </div>
  );
}
