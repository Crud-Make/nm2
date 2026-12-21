import { Button } from "@/ui/button";

import type { usePaginas } from "../paginas";

interface Props {
  paginas: ReturnType<typeof usePaginas>;
  proximo: string | undefined;
  carregando: boolean;
}

export function NavegacaoDePaginas({ paginas, proximo, carregando }: Props) {
  if (paginas.pagina === 1 && proximo === undefined) return null;
  return (
    <div className="flex items-center gap-2 text-sm">
      <Button
        variante="contorno"
        className="h-8"
        disabled={paginas.pagina === 1 || carregando}
        onClick={paginas.voltar}
      >
        Página anterior
      </Button>
      <span className="text-muted-foreground tabular-nums">Página {paginas.pagina}</span>
      <Button
        variante="contorno"
        className="h-8"
        disabled={proximo === undefined || carregando}
        onClick={() => proximo !== undefined && paginas.avancar(proximo)}
      >
        Próxima página
      </Button>
    </div>
  );
}
