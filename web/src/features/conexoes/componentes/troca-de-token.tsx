import { useState, type FormEvent } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useTrocarToken, type CanalDoToken } from "../api/conexoes";

interface Props {
  canal: CanalDoToken;
  nome: string;
  aoFechar: () => void;
}

// o botão "Trocar token" fica na linha da conexão; aqui só o campo
export function TrocaDeToken({ canal, nome, aoFechar }: Props) {
  const [token, setToken] = useState("");
  const troca = useTrocarToken(canal);
  function salvar(evento: FormEvent) {
    evento.preventDefault();
    troca.mutate(token, { onSuccess: aoFechar });
  }
  return (
    <form onSubmit={salvar} className="space-y-2">
      <Label htmlFor={`token-${canal}`}>Novo token do {nome}</Label>
      <Input
        id={`token-${canal}`}
        type="password"
        autoComplete="off"
        value={token}
        onChange={(e) => setToken(e.target.value)}
        aria-invalid={troca.isError}
      />
      {troca.isError && (
        <p role="alert" className="text-sm text-atencao">
          {ehStatus(troca.error, 422)
            ? "Token inválido ou de outra conta."
            : "Não foi possível salvar o token. Tente de novo."}
        </p>
      )}
      <div className="flex gap-2">
        <Button type="submit" disabled={token === "" || troca.isPending}>
          {troca.isPending ? "Salvando…" : "Salvar"}
        </Button>
        <Button variante="fantasma" onClick={aoFechar}>
          Cancelar
        </Button>
      </div>
    </form>
  );
}
