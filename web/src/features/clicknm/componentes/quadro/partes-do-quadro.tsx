import { Button } from "@/ui/button";
import { Carregando, Esqueleto } from "@/ui/estado";

import type { ColunaDaTarefa } from "./regras-do-quadro";

export function VazioDaColuna({ alvo }: { alvo: boolean }) {
  return (
    <p className="py-6 text-center text-[11px] text-muted-foreground">
      {alvo ? "Solte aqui" : "Nenhuma tarefa"}
    </p>
  );
}

interface CarregarMaisProps {
  coluna: ColunaDaTarefa;
  carregando: boolean;
  erro: boolean;
  aoCarregar: () => void;
}

// a consulta traz 50 por coluna; cada pedido traz a próxima página de 200
export function CarregarMais({ coluna, carregando, erro, aoCarregar }: CarregarMaisProps) {
  if (coluna.itens.length >= coluna.total) return null;
  return (
    <div className="flex flex-col items-center gap-1">
      {erro && (
        <p className="text-[11px] text-destructive">Não foi possível carregar mais tarefas.</p>
      )}
      <Button
        variante="contorno"
        className="h-7 text-xs"
        disabled={carregando}
        onClick={aoCarregar}
      >
        Carregar mais tarefas
      </Button>
    </div>
  );
}

export function CarregandoQuadro() {
  return (
    <Carregando rotulo="Carregando o quadro">
      <div className="flex gap-2 p-2">
        {[0, 1, 2].map((i) => (
          <Esqueleto key={i} className="h-64 w-60 shrink-0" />
        ))}
      </div>
    </Carregando>
  );
}
