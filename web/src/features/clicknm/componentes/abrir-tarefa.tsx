import { useEffect } from "react";

import { useFicha } from "../api/ficha";

interface Props {
  tarefaId: string;
  aoAchar: (listaId: string, tarefaId: string) => void;
}

// o aviso da Central (menção, comentário atribuído) leva só a tarefa: acha a lista dela e abre o painel
export function AbrirTarefa({ tarefaId, aoAchar }: Props) {
  const ficha = useFicha(tarefaId);
  const listaId = ficha.data?.listaId;
  useEffect(() => {
    if (listaId !== undefined) aoAchar(listaId, tarefaId);
  }, [listaId, tarefaId, aoAchar]);
  if (ficha.isError || (ficha.isSuccess && listaId === undefined)) {
    return (
      <p role="alert" className="p-6 text-sm text-destructive">
        Esta tarefa não existe mais ou você não tem acesso a ela.
      </p>
    );
  }
  return <p className="p-6 text-sm text-muted-foreground">Abrindo a tarefa…</p>;
}
