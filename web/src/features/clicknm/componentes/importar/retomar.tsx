import { useState, type FormEvent } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useRetomarImportacao, type Importacao } from "../../api/importacoes";
import { ErroPerto } from "../erro-perto";
import { erroDoToken } from "./textos";

const COM_MARCO =
  "Trazer o que mudou busca só as tarefas alteradas no ClickUp desde a última sincronização. Reler tudo busca todas de novo e grava por cima do que foi editado no NM.";
// sem marco, a API relê tudo nos dois botões (spec 102, cenário 5)
const SEM_MARCO =
  "Esta importação ainda não tem uma sincronização sem falhas: as duas opções releem tudo e gravam por cima do que foi editado no NM.";

// falhou retoma do cursor; concluída traz só o que mudou no ClickUp ou, a pedido, relê tudo
export function Retomar({ importacao: i }: { importacao: Importacao }) {
  const pedeToken = !i.temToken || i.motivo === "token_invalido";
  const [token, setToken] = useState("");
  const retomar = useRetomarImportacao(i.id, token);
  const falhou = i.estado === "falhou";
  const parado = retomar.isPending || (pedeToken && token.trim() === "");
  const rodar = (completa: boolean) => retomar.mutate(completa, { onSettled: () => setToken("") });
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    rodar(false);
  };
  const erro = ehStatus(retomar.error, 409)
    ? "Já há uma importação rodando neste escritório."
    : erroDoToken(retomar.error);
  return (
    <form onSubmit={enviar} className="flex flex-col gap-2">
      {pedeToken && (
        <TokenNovo id={i.id} valor={token} invalido={erro !== undefined} aoMudar={setToken} />
      )}
      <div className="flex flex-wrap gap-2">
        <Button type="submit" className="h-9" disabled={parado}>
          {retomar.isPending ? "Enviando…" : falhou ? "Retomar" : "Trazer o que mudou"}
        </Button>
        {!falhou && (
          <Button variante="contorno" className="h-9" disabled={parado} onClick={() => rodar(true)}>
            Reler tudo
          </Button>
        )}
      </div>
      {!falhou && (
        <p className="text-[13px] text-muted-foreground">
          {i.sincronizadaAte === undefined ? SEM_MARCO : COM_MARCO}
        </p>
      )}
      <ErroPerto texto={erro} />
    </form>
  );
}

interface TokenProps {
  id: string;
  valor: string;
  invalido: boolean;
  aoMudar: (v: string) => void;
}

function TokenNovo(p: TokenProps) {
  return (
    <>
      <label htmlFor={`token-${p.id}`} className="text-[13px] font-medium">
        Token novo do ClickUp
      </label>
      <p className="text-[13px] text-muted-foreground">
        No ClickUp: Configurações → Apps → API Token (começa com pk_).
      </p>
      <Input
        id={`token-${p.id}`}
        type="password"
        autoComplete="off"
        spellCheck={false}
        value={p.valor}
        aria-invalid={p.invalido}
        onChange={(e) => p.aoMudar(e.target.value)}
        className="h-9 max-w-sm"
      />
    </>
  );
}
