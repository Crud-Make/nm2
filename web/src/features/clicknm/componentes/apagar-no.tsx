import { Button } from "@/ui/button";

import { ErroDoApagar, useEscritasDoNo, type Alvo, type Conteudo } from "../api/estrutura";
import { ErroPerto, mensagemDoErro } from "./erro-perto";

interface Props {
  alvo: Alvo;
  nome: string;
  aoFeito: () => void;
  aoVoltar: () => void;
}

function plural(n: number, um: string, varios: string) {
  return `${n} ${n === 1 ? um : varios}`;
}

export function textoDoConteudo(c: Conteudo): string {
  return [
    plural(c.pastas, "pasta", "pastas"),
    plural(c.listas, "lista", "listas"),
    plural(c.tarefas, "tarefa", "tarefas"),
  ].join(", ");
}

// 409: tem conteúdo, mostra a contagem e pede o confirmar; 422: o espaço padrão e a Entrada não apagam
function erroDoApagar(erro: Error | null): string | undefined {
  if (erro instanceof ErroDoApagar && erro.status === 409) return undefined;
  if (erro instanceof ErroDoApagar && erro.status === 422) {
    return erro.titulo ?? "Este lugar não pode ser apagado.";
  }
  return mensagemDoErro(erro);
}

// apagar é sempre para a Lixeira (30 dias); com conteúdo, a API pede a confirmação com a contagem
export function ApagarNo({ alvo, nome, aoFeito, aoVoltar }: Props) {
  const { apagar } = useEscritasDoNo();
  const conteudo = apagar.error instanceof ErroDoApagar ? apagar.error.conteudo : undefined;
  const pedir = (confirmar: boolean) => apagar.mutate({ alvo, confirmar }, { onSuccess: aoFeito });
  return (
    <div className="flex flex-col gap-2">
      {conteudo === undefined ? (
        <p>Vai para a Lixeira e pode ser restaurado em até 30 dias.</p>
      ) : (
        <p role="alert">
          Dentro de {nome} há {textoDoConteudo(conteudo)}. Tudo vai junto para a Lixeira.
        </p>
      )}
      <ErroPerto texto={erroDoApagar(apagar.error)} />
      <div className="flex flex-wrap gap-2">
        <Button
          className="h-8 bg-destructive hover:bg-destructive/90"
          disabled={apagar.isPending}
          onClick={() => pedir(conteudo !== undefined)}
        >
          {conteudo === undefined ? `Apagar ${nome}` : "Apagar com o conteúdo"}
        </Button>
        <Button variante="contorno" className="h-8" onClick={aoVoltar}>
          Voltar
        </Button>
      </div>
    </div>
  );
}
