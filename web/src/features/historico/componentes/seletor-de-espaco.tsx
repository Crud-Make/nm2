import { Button } from "@/ui/button";

import { useEspacos } from "../api/seletores";

interface Props {
  valor: string;
  aoEscolher: (id: string, nome: string) => void;
}

// mostra o nome, guarda o id; só os espaços do escritório da sessão
export function SeletorDeEspaco({ valor, aoEscolher }: Props) {
  const espacos = useEspacos();
  if (espacos.isPending)
    return (
      <span role="status" className="text-muted-foreground">
        Lendo os espaços…
      </span>
    );
  if (espacos.isError)
    return (
      <span role="alert" className="flex items-center gap-2 text-destructive">
        {espacos.error.message}
        <Button variante="contorno" className="h-8" onClick={() => void espacos.refetch()}>
          Tentar de novo
        </Button>
      </span>
    );
  if (espacos.data.length === 0)
    return <span className="text-muted-foreground">Nenhum espaço no ClickNM do escritório.</span>;
  return (
    <select
      aria-label="Espaço do NM"
      className="h-8 max-w-80 rounded-md border bg-card px-2"
      value={valor}
      onChange={(e) => {
        const escolhido = espacos.data.find((x) => x.id === e.target.value);
        aoEscolher(escolhido?.id ?? "", escolhido?.nome ?? "");
      }}
    >
      <option value="">Escolha o espaço</option>
      {espacos.data.map((e) => (
        <option key={e.id} value={e.id}>
          {e.nome}
          {e.privado ? " (privado)" : ""}
        </option>
      ))}
    </select>
  );
}
