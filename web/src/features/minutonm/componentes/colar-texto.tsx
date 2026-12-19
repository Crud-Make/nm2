import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useColarTexto } from "../api/arquivos";
import { detalheDoErro } from "../api/problema";
import { useChaveDoPedido } from "./chave-do-pedido";
import { FormularioDeOrigem } from "./formulario-de-origem";

const LIMITE_TEXTO = 600_000;
const LIMITE_TITULO = 160;
const numero = new Intl.NumberFormat("pt-BR");

// conta e corta por caractere (code point), como o servidor, e não por unidade UTF-16
const caracteres = (valor: string): number => [...valor].length;
const cortar = (valor: string, limite: number): string =>
  caracteres(valor) > limite ? [...valor].slice(0, limite).join("") : valor;
const AREA =
  "w-full rounded-lg border border-input bg-card px-3 py-2 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none";

function avisoDoErro(erro: unknown): string {
  if (ehStatus(erro, 422))
    return detalheDoErro(erro) ?? "O texto está vazio. Cole um texto.";
  if (ehStatus(erro, 429))
    return "Muitos textos seguidos. Espere um minuto e tente de novo.";
  return "Não foi possível guardar o texto. Confira a conexão e tente de novo.";
}

interface Props {
  contatoId: string;
  aoTerminar: () => void;
}

// texto colado (petição, e-mail, decisão) vira documento do processo pronto na hora
export function ColarTexto({ contatoId, aoTerminar }: Props) {
  const colar = useColarTexto(contatoId);
  const { chaveDe, aoResponder } = useChaveDoPedido();
  const [titulo, setTitulo] = useState("");
  const [texto, setTexto] = useState("");
  const enviar = () => {
    const chaveIdempotencia = chaveDe(`${titulo}\n${texto}`);
    colar.mutate(
      { titulo: titulo.trim(), texto, chaveIdempotencia },
      aoResponder(aoTerminar),
    );
  };
  return (
    <FormularioDeOrigem
      rotulo="Colar texto"
      aviso={colar.isError ? avisoDoErro(colar.error) : null}
      enviando={colar.isPending}
      podeEnviar={titulo.trim() !== "" && texto.trim() !== ""}
      acao={{ rotulo: "Guardar texto", enviando: "Guardando…" }}
      aoEnviar={enviar}
      aoCancelar={aoTerminar}
    >
      <div className="space-y-1">
        <Label htmlFor="texto-titulo">Título</Label>
        <Input
          id="texto-titulo"
          value={titulo}
          onChange={(e) => setTitulo(cortar(e.target.value, LIMITE_TITULO))}
        />
      </div>
      <CampoDoTexto texto={texto} aoMudar={setTexto} />
    </FormularioDeOrigem>
  );
}

function CampoDoTexto({
  texto,
  aoMudar,
}: {
  texto: string;
  aoMudar: (texto: string) => void;
}) {
  return (
    <div className="space-y-1">
      <Label htmlFor="texto-colado">Texto</Label>
      <textarea
        id="texto-colado"
        rows={8}
        className={AREA}
        value={texto}
        onChange={(e) => aoMudar(cortar(e.target.value, LIMITE_TEXTO))}
      />
      <p className="text-right text-xs text-muted-foreground tabular-nums">
        {numero.format(caracteres(texto))} de {numero.format(LIMITE_TEXTO)}{" "}
        caracteres
      </p>
    </div>
  );
}
