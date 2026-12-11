import { useId, useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

interface Props {
  rotulo: string;
  inicial: string;
  salvar: {
    mutate: (nome: string) => void;
    isPending: boolean;
    isError: boolean;
    isSuccess: boolean;
    reset: () => void;
  };
}

export function CampoDeNome({ rotulo, inicial, salvar }: Props) {
  const id = useId();
  const [nome, setNome] = useState(inicial);
  const limpo = nome.trim();
  const aoEnviar = (evento: FormEvent) => {
    evento.preventDefault();
    salvar.mutate(limpo);
  };
  return (
    <form onSubmit={aoEnviar} className="space-y-1.5">
      <Label htmlFor={id}>{rotulo}</Label>
      <div className="flex flex-wrap gap-2">
        <Input
          id={id}
          value={nome}
          maxLength={120}
          onChange={(e) => {
            setNome(e.target.value);
            salvar.reset();
          }}
          className="max-w-sm flex-1"
        />
        <Button
          type="submit"
          disabled={limpo === "" || limpo === inicial || salvar.isPending}
        >
          {salvar.isPending ? "Salvando…" : "Salvar"}
        </Button>
      </div>
      {salvar.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não deu para salvar. Tente de novo.
        </p>
      )}
      {salvar.isSuccess && (
        <p role="status" className="text-sm text-muted-foreground">
          Salvo.
        </p>
      )}
    </form>
  );
}
