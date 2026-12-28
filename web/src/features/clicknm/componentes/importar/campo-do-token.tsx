import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useGuardarToken } from "../../api/conexao-clickup";
import { ErroPerto } from "../erro-perto";
import { erroDoToken } from "./textos";

// contrato: o token tem de 8 a 200 caracteres
const MENOR_TOKEN = 8;
const AJUDA = "token-clickup-ajuda";

interface Props {
  aoGuardar?: () => void;
  aoCancelar?: () => void;
}

export function CampoDoToken({ aoGuardar, aoCancelar }: Props) {
  const [digitado, setToken] = useState("");
  const token = digitado.trim();
  const guardar = useGuardarToken(token);
  const erro = erroDoToken(guardar.error);
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    // depois do envio o token sai da tela; com erro, a pessoa cola de novo
    guardar.mutate(undefined, {
      onSuccess: aoGuardar,
      onSettled: () => setToken(""),
    });
  };
  return (
    <form onSubmit={enviar} className="flex flex-col gap-2">
      <label htmlFor="token-clickup" className="text-[13px] font-medium">
        Token pessoal do ClickUp
      </label>
      <OndeAchar />
      <div className="flex flex-wrap gap-2">
        <Input
          id="token-clickup"
          type="password"
          autoComplete="off"
          spellCheck={false}
          maxLength={200}
          value={digitado}
          aria-describedby={AJUDA}
          aria-invalid={erro !== undefined}
          onChange={(e) => setToken(e.target.value)}
          className="h-9 max-w-sm"
        />
        <Botoes
          pronto={token.length >= MENOR_TOKEN}
          enviando={guardar.isPending}
          aoCancelar={aoCancelar}
        />
      </div>
      <ErroPerto texto={erro} />
    </form>
  );
}

function OndeAchar() {
  return (
    <p id={AJUDA} className="text-[13px] text-muted-foreground">
      No ClickUp: Configurações → Apps → API Token (começa com pk_). Use o de quem tem acesso a tudo
      que se quer importar: o que essa pessoa não vê não entra.
    </p>
  );
}

interface BotoesProps {
  pronto: boolean;
  enviando: boolean;
  aoCancelar: (() => void) | undefined;
}

function Botoes({ pronto, enviando, aoCancelar }: BotoesProps) {
  return (
    <>
      <Button type="submit" className="h-9" disabled={!pronto || enviando}>
        {enviando ? "Conferindo…" : "Conferir e guardar"}
      </Button>
      {aoCancelar !== undefined && (
        <Button variante="contorno" className="h-9" onClick={aoCancelar}>
          Cancelar
        </Button>
      )}
    </>
  );
}
