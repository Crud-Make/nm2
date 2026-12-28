import type { UseQueryResult } from "@tanstack/react-query";
import type { ReactNode } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

export function CabecalhoDoCadastro({
  titulo,
  aoFechar,
}: {
  titulo: string;
  aoFechar: () => void;
}) {
  return (
    <header className="flex items-center gap-3">
      <h1 className="flex-1 text-[15px] font-semibold">{titulo}</h1>
      <Button variante="contorno" className="h-8" onClick={aoFechar}>
        Fechar
      </Button>
    </header>
  );
}

interface ListaProps<T> {
  consulta: UseQueryResult<T[]>;
  carregando: string;
  erro: string;
  vazio: string;
  children: (itens: T[]) => ReactNode;
}

// carregando, erro e vazio iguais nos dois cadastros; a linha de cada um vem de fora
export function ListaDoCadastro<T>({ consulta, carregando, erro, vazio, children }: ListaProps<T>) {
  if (consulta.isPending) {
    return (
      <Carregando rotulo={carregando}>
        <Esqueleto className="h-24" />
      </Carregando>
    );
  }
  if (consulta.isLoadingError) {
    return <EstadoErro mensagem={erro} aoTentar={() => void consulta.refetch()} />;
  }
  if (consulta.data.length === 0) {
    return <p className="text-[13px] text-muted-foreground">{vazio}</p>;
  }
  return (
    <>
      <AvisoDeFalha consulta={consulta} />
      <ul className="rounded-lg border">{children(consulta.data)}</ul>
    </>
  );
}
