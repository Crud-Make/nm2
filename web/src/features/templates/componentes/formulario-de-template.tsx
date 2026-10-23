import { useState, type FormEvent } from "react";

import { ehStatus, ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useCriarTemplate, type NovoTemplate } from "../api/templates";
import { CATEGORIAS, IDIOMAS, variaveisDoTexto } from "../formatacao";

const CAMPO =
  "w-full rounded-lg border border-input bg-card px-3 text-sm focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/30 focus-visible:outline-none";

function mensagemDoErro(erro: Error): string {
  if (ehStatus(erro, 422)) {
    const motivo = erro instanceof ErroDaApi ? erro.titulo : undefined;
    return `A Meta recusou: ${motivo ?? "revise o texto e o nome."}`;
  }
  if (ehStatus(erro, 503)) return "A Meta não respondeu. Tente de novo em instantes.";
  return "Não foi possível criar o template. Revise os campos e tente de novo.";
}

function useRascunho(aoFechar: () => void) {
  const [nome, setNome] = useState("");
  const [idioma, setIdioma] = useState<string>(IDIOMAS[0]);
  const [categoria, setCategoria] = useState<NovoTemplate["categoria"]>("utilidade");
  const [texto, setTexto] = useState("");
  const [exemplos, setExemplos] = useState<Record<string, string>>({});
  const criar = useCriarTemplate();
  const variaveis = variaveisDoTexto(texto);
  const completo =
    /^[a-z0-9_]{1,512}$/.test(nome) &&
    texto.trim() !== "" &&
    variaveis.every((v) => (exemplos[v] ?? "").trim() !== "");
  function enviar(evento: FormEvent) {
    evento.preventDefault();
    const usados = Object.fromEntries(variaveis.map((v) => [v, (exemplos[v] ?? "").trim()]));
    criar.mutate(
      { nome, idioma, categoria, texto: texto.trim(), exemplos: usados },
      { onSuccess: aoFechar },
    );
  }
  return {
    campos: { nome, idioma, categoria, texto, exemplos, variaveis },
    mudar: { setNome, setIdioma, setCategoria, setTexto, setExemplos },
    criar,
    completo,
    enviar,
  };
}

export function FormularioDeTemplate({ aoFechar }: { aoFechar: () => void }) {
  const { campos, mudar, criar, completo, enviar } = useRascunho(aoFechar);
  return (
    <form onSubmit={enviar} aria-label="Novo template" className="max-w-xl space-y-4 border-b pb-6">
      <NomeDoTemplate nome={campos.nome} aoMudar={mudar.setNome} />
      <IdiomaECategoria
        idioma={campos.idioma}
        categoria={campos.categoria}
        aoIdioma={mudar.setIdioma}
        aoCategoria={mudar.setCategoria}
      />
      <TextoDoTemplate texto={campos.texto} aoMudar={mudar.setTexto} />
      <Exemplos
        variaveis={campos.variaveis}
        exemplos={campos.exemplos}
        aoMudar={mudar.setExemplos}
      />
      {criar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErro(criar.error)}
        </p>
      )}
      <div className="flex gap-2">
        <Button type="submit" disabled={!completo || criar.isPending}>
          {criar.isPending ? "Enviando para a Meta…" : "Enviar para análise"}
        </Button>
        <Button variante="fantasma" onClick={aoFechar}>
          Cancelar
        </Button>
      </div>
    </form>
  );
}

function NomeDoTemplate({ nome, aoMudar }: { nome: string; aoMudar: (nome: string) => void }) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor="tpl-nome">Nome</Label>
      <Input
        id="tpl-nome"
        value={nome}
        onChange={(e) => aoMudar(e.target.value)}
        placeholder="retorno_do_processo"
      />
      <p className="text-xs text-muted-foreground">
        Só letras minúsculas, números e sublinhado. A Meta não deixa mudar depois.
      </p>
    </div>
  );
}

function TextoDoTemplate({ texto, aoMudar }: { texto: string; aoMudar: (texto: string) => void }) {
  return (
    <div className="space-y-1.5">
      <Label htmlFor="tpl-texto">Texto</Label>
      <textarea
        id="tpl-texto"
        rows={4}
        maxLength={1024}
        className={`${CAMPO} py-2`}
        value={texto}
        onChange={(e) => aoMudar(e.target.value)}
      />
      <p className="text-xs text-muted-foreground">
        Use {"{{1}}"}, {"{{2}}"} onde entram os dados do cliente. Até 1.024 caracteres.
      </p>
    </div>
  );
}

interface PropsDeIdiomaECategoria {
  idioma: string;
  categoria: NovoTemplate["categoria"];
  aoIdioma: (idioma: string) => void;
  aoCategoria: (categoria: NovoTemplate["categoria"]) => void;
}

function IdiomaECategoria({ idioma, categoria, aoIdioma, aoCategoria }: PropsDeIdiomaECategoria) {
  return (
    <div className="grid grid-cols-2 gap-3">
      <div className="space-y-1.5">
        <Label htmlFor="tpl-idioma">Idioma</Label>
        <select
          id="tpl-idioma"
          className={`${CAMPO} h-10`}
          value={idioma}
          onChange={(e) => aoIdioma(e.target.value)}
        >
          {IDIOMAS.map((i) => (
            <option key={i}>{i}</option>
          ))}
        </select>
      </div>
      <div className="space-y-1.5">
        <Label htmlFor="tpl-categoria">Categoria</Label>
        <select
          id="tpl-categoria"
          className={`${CAMPO} h-10`}
          value={categoria}
          onChange={(e) => aoCategoria(e.target.value as NovoTemplate["categoria"])}
        >
          {Object.entries(CATEGORIAS).map(([valor, rotulo]) => (
            <option key={valor} value={valor}>
              {rotulo}
            </option>
          ))}
        </select>
      </div>
    </div>
  );
}

interface PropsDeExemplos {
  variaveis: string[];
  exemplos: Record<string, string>;
  aoMudar: (exemplos: Record<string, string>) => void;
}

// a Meta exige um exemplo por variável
function Exemplos({ variaveis, exemplos, aoMudar }: PropsDeExemplos) {
  return variaveis.map((v) => (
    <div key={v} className="space-y-1.5">
      <Label htmlFor={`tpl-ex-${v}`}>Exemplo para {`{{${v}}}`}</Label>
      <Input
        id={`tpl-ex-${v}`}
        value={exemplos[v] ?? ""}
        onChange={(e) => aoMudar({ ...exemplos, [v]: e.target.value })}
      />
    </div>
  ));
}
