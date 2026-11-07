import { useState } from "react";

import { Button } from "@/ui/button";

import { useMoverAbertas } from "../../api/sprints";
import { ErroPerto, mensagemDoErro } from "../erro-perto";

// a resposta à sprint fechada com tarefas abertas: no aviso da Central e na faixa da sprint fechada
export function EscolhaDasAbertas({ listaId }: { listaId: string }) {
  const mover = useMoverAbertas(listaId);
  const [lembrar, setLembrar] = useState(false);
  if (mover.isSuccess) {
    const { movidas } = mover.data;
    return (
      <p role="status" className="text-sm text-texto-2">
        {mover.variables.mover
          ? `${movidas} ${movidas === 1 ? "tarefa foi" : "tarefas foram"} para a sprint atual`
          : "As tarefas abertas ficaram nesta sprint"}
      </p>
    );
  }
  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap items-center gap-2">
        <Button
          className="h-8"
          disabled={mover.isPending}
          onClick={() => mover.mutate({ mover: true, lembrar })}
        >
          Mover as abertas para a sprint atual
        </Button>
        <Button
          variante="contorno"
          className="h-8"
          disabled={mover.isPending}
          onClick={() => mover.mutate({ mover: false, lembrar })}
        >
          Deixar onde estão
        </Button>
        <label className="flex items-center gap-1.5 text-sm text-texto-2">
          <input type="checkbox" checked={lembrar} onChange={(e) => setLembrar(e.target.checked)} />
          Lembrar a escolha
        </label>
      </div>
      <ErroPerto texto={mensagemDoErro(mover.error)} />
    </div>
  );
}
