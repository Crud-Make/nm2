import { useState, type FormEvent } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useTrocarSenha } from "../api/gerais";

const MINIMO = 8;

export function TrocarSenha() {
  const trocar = useTrocarSenha();
  const [atual, setAtual] = useState("");
  const [nova, setNova] = useState("");
  const [confirma, setConfirma] = useState("");
  const aviso =
    nova !== "" && nova.length < MINIMO
      ? `A nova senha precisa de ao menos ${MINIMO} caracteres.`
      : confirma !== "" && confirma !== nova
        ? "A confirmação não bate com a nova senha."
        : null;
  const pode =
    atual !== "" &&
    nova.length >= MINIMO &&
    confirma === nova &&
    !trocar.isPending;
  const aoEnviar = (evento: FormEvent) => {
    evento.preventDefault();
    trocar.mutate(
      { senhaAtual: atual, senhaNova: nova },
      {
        onSuccess: () => {
          setAtual("");
          setNova("");
          setConfirma("");
        },
      },
    );
  };
  const campo = (
    id: string,
    rotulo: string,
    valor: string,
    mudar: (v: string) => void,
    auto: string,
  ) => (
    <div className="space-y-1.5">
      <Label htmlFor={id}>{rotulo}</Label>
      <Input
        id={id}
        type="password"
        autoComplete={auto}
        value={valor}
        onChange={(e) => {
          mudar(e.target.value);
          trocar.reset();
        }}
        className="max-w-sm"
      />
    </div>
  );
  return (
    <form onSubmit={aoEnviar} className="space-y-3">
      {campo("senha-atual", "Senha atual", atual, setAtual, "current-password")}
      {campo("senha-nova", "Nova senha", nova, setNova, "new-password")}
      {campo(
        "senha-confirma",
        "Confirmar nova senha",
        confirma,
        setConfirma,
        "new-password",
      )}
      {aviso && <p className="text-sm text-destructive">{aviso}</p>}
      {trocar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {ehStatus(trocar.error, 422)
            ? "Senha atual incorreta ou nova senha fraca."
            : "Não deu para trocar a senha. Tente de novo."}
        </p>
      )}
      {trocar.isSuccess && (
        <p role="status" className="text-sm text-muted-foreground">
          Senha trocada.
        </p>
      )}
      <Button type="submit" disabled={!pode}>
        {trocar.isPending ? "Trocando…" : "Trocar senha"}
      </Button>
    </form>
  );
}
