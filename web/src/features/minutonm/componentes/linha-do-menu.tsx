import { Button } from "@/ui/button";

// estados do menu do "/" e do "@": uma linha de texto ou o erro com tentar de novo
export function LinhaDoMenu({ texto }: { texto: string }) {
  return <p className="px-2 py-1.5 text-sm text-muted-foreground">{texto}</p>;
}

export function ErroDoMenu({
  mensagem,
  aoTentar,
}: {
  mensagem: string;
  aoTentar: () => void;
}) {
  return (
    <div role="alert" className="flex items-center gap-2 px-2 py-1.5">
      <p className="text-sm text-destructive">{mensagem}</p>
      <Button variante="contorno" className="h-8" onClick={aoTentar}>
        Tentar de novo
      </Button>
    </div>
  );
}
