import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import {
  mensagemDoGrupo,
  useApagarGrupo,
  useCriarGrupo,
  useRenomearGrupo,
  type GrupoCliente,
} from "../api/grupos";
import { Icone } from "./icones";

const FUNDO = "fixed inset-0 z-50 grid place-items-center bg-black/40 p-4";
const CAIXA = "w-full max-w-sm space-y-4 rounded-xl border bg-card p-5 shadow-lg";

// cria a pasta (sem grupo) ou renomeia a que veio (spec 092)
export function NomeDaPasta({ grupo, aoFechar }: { grupo?: GrupoCliente; aoFechar: () => void }) {
  const [nome, setNome] = useState(grupo?.nome ?? "");
  const [erro, setErro] = useState<string>();
  const criar = useCriarGrupo();
  const renomear = useRenomearGrupo();
  const pendente = criar.isPending || renomear.isPending;
  const enviar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    const limpo = nome.trim();
    if (limpo === "") return setErro("Nome da pasta é obrigatório");
    const fim = { onSuccess: aoFechar, onError: (e: Error) => setErro(mensagemDoGrupo(e)) };
    if (grupo === undefined) criar.mutate(limpo, fim);
    else renomear.mutate({ id: grupo.id, nome: limpo }, fim);
  };
  const titulo = grupo === undefined ? "Nova pasta" : "Renomear pasta";
  return (
    <div className={FUNDO}>
      <form
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-nome-da-pasta"
        noValidate
        onSubmit={enviar}
        className={CAIXA}
      >
        <h2 id="titulo-nome-da-pasta" className="flex items-center gap-2 font-semibold">
          <Icone nome="pasta" classe="size-5 text-primary" /> {titulo}
        </h2>
        <label className="block space-y-1.5">
          <span className="text-xs text-muted-foreground">Nome da pasta</span>
          <Input
            autoFocus
            name="nome"
            maxLength={80}
            placeholder="Ex.: Clientes previdenciários"
            value={nome}
            onChange={(e) => setNome(e.target.value)}
            aria-invalid={erro !== undefined}
          />
        </label>
        {erro !== undefined && (
          <p role="alert" className="text-xs text-destructive">
            {erro}
          </p>
        )}
        <div className="flex justify-end gap-2">
          <Button variante="contorno" onClick={aoFechar}>
            Cancelar
          </Button>
          <Button type="submit" disabled={pendente}>
            {grupo === undefined ? "Criar pasta" : "Salvar nome"}
          </Button>
        </div>
      </form>
    </div>
  );
}

// apagar a pasta não apaga cliente: eles ficam sem pasta (spec 092, critério 4)
export function ApagarPastaDeClientes({
  grupo,
  aoFechar,
  aoApagar,
}: {
  grupo: GrupoCliente;
  aoFechar: () => void;
  aoApagar: () => void;
}) {
  const apagar = useApagarGrupo();
  const clientes = grupo.clientes ?? 0;
  return (
    <div className={FUNDO}>
      <div role="dialog" aria-modal="true" aria-labelledby="titulo-apagar-grupo" className={CAIXA}>
        <h2
          id="titulo-apagar-grupo"
          className="flex items-center gap-2 font-semibold text-destructive"
        >
          <Icone nome="lixeira" classe="size-5" /> Apagar pasta
        </h2>
        <p className="text-sm text-muted-foreground">
          <strong className="text-foreground">{grupo.nome}</strong> sai da lista.{" "}
          {clientes === 0
            ? "Ela não tem clientes."
            : `${clientes === 1 ? "O cliente dela continua" : `Os ${clientes} clientes dela continuam`} na Controladoria, sem pasta.`}
        </p>
        {apagar.isError && (
          <p role="alert" className="text-xs text-destructive">
            Não foi possível apagar a pasta. Tente de novo.
          </p>
        )}
        <div className="flex justify-end gap-2">
          <Button variante="contorno" onClick={aoFechar}>
            Cancelar
          </Button>
          <Button
            className="bg-destructive text-white hover:bg-destructive/90"
            disabled={apagar.isPending}
            onClick={() =>
              apagar.mutate(grupo.id, {
                onSuccess: () => {
                  aoApagar();
                  aoFechar();
                },
              })
            }
          >
            Apagar pasta
          </Button>
        </div>
      </div>
    </div>
  );
}
