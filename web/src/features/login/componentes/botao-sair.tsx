import { Button } from "@/ui/button";

import { useSair } from "../api/sessao";

export function BotaoSair({ aoSair }: { aoSair: () => void }) {
  const saida = useSair();
  return (
    <Button
      variante="fantasma"
      className="h-8 px-3"
      disabled={saida.isPending}
      onClick={() => saida.mutate(undefined, { onSuccess: aoSair })}
    >
      {saida.isPending ? "Saindo…" : "Sair"}
    </Button>
  );
}
