import { useState, type FormEvent } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useRetomarImportacao, type Importacao } from "../../api/importacoes";
import { ErroPerto } from "../erro-perto";
import { CaixaDoCaco } from "./caixa-do-caco";
import { erroDoToken } from "./textos";

// falhou retoma do cursor; concluída roda de novo do início e atualiza pelo mapa
export function Retomar({ importacao: i }: { importacao: Importacao }) {
  const pedeToken = !i.temToken || i.motivo === "token_invalido";
  const [token, setToken] = useState("");
  // parte do que a importação guardou; sem nada guardado, desmarcada
  const [indexarNoCaco, setIndexarNoCaco] = useState(i.indexarNoCaco === true);
  const retomar = useRetomarImportacao(i.id, token);
  const rotulo = i.estado === "falhou" ? "Retomar" : "Importar de novo";
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    retomar.mutate(indexarNoCaco, { onSettled: () => setToken("") });
  };
  const erro = ehStatus(retomar.error, 409)
    ? "Já há uma importação rodando neste escritório."
    : erroDoToken(retomar.error);
  return (
    <form onSubmit={enviar} className="flex flex-col gap-2">
      {pedeToken && (
        <TokenNovo id={i.id} valor={token} invalido={erro !== undefined} aoMudar={setToken} />
      )}
      <CaixaDoCaco id={`caco-${i.id}`} marcado={indexarNoCaco} aoMudar={setIndexarNoCaco} />
      <Button
        type="submit"
        className="h-9 self-start"
        disabled={retomar.isPending || (pedeToken && token.trim() === "")}
      >
        {retomar.isPending ? "Enviando…" : rotulo}
      </Button>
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
