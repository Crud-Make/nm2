import { useId, useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useTrocarChave, type Provedor } from "../api/chaves";
import { erroAoSalvar, PROVEDORES } from "../formatacao";

export function TrocarChave({ provedor }: { provedor: Provedor }) {
  const id = useId();
  const { nome, uso } = PROVEDORES[provedor];
  const [chave, setChave] = useState("");
  const trocar = useTrocarChave(provedor);
  const aoEnviar = (evento: FormEvent) => {
    evento.preventDefault();
    trocar.mutate(chave.trim(), { onSuccess: () => setChave("") });
  };
  return (
    <form onSubmit={aoEnviar} className="space-y-1.5">
      {/* o uso entra no rótulo: há duas chaves da OpenAI */}
      <Label htmlFor={id}>
        Nova chave da {nome} — {uso}
      </Label>
      <div className="flex flex-wrap gap-2">
        <Input
          id={id}
          type="password"
          autoComplete="off"
          spellCheck={false}
          value={chave}
          onChange={(e) => {
            setChave(e.target.value);
            trocar.reset();
          }}
          className="max-w-sm flex-1"
        />
        <Button type="submit" disabled={chave.trim() === "" || trocar.isPending}>
          {trocar.isPending ? "Testando…" : "Testar e salvar"}
        </Button>
      </div>
      <Retorno erro={trocar.isError ? trocar.error : null} salvou={trocar.isSuccess} />
    </form>
  );
}

function Retorno({ erro, salvou }: { erro: unknown; salvou: boolean }) {
  if (erro !== null) {
    return (
      <p role="alert" className="text-sm text-destructive">
        {erroAoSalvar(erro)}
      </p>
    );
  }
  if (!salvou) return null;
  return (
    <p role="status" className="text-sm text-muted-foreground">
      Chave aceita pelo provedor e salva.
    </p>
  );
}
