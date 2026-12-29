import { useState } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";

import {
  useApagarMemoria,
  useEditarMemoria,
  useMemoriasDoCaco,
  type CacoMemoria,
} from "../../api/caco";

const TIPO: Record<CacoMemoria["tipo"], string> = {
  fato: "Fato",
  preferencia: "Preferência",
  combinado: "Combinado",
  pendencia: "Pendência",
  correcao: "Correção",
  acerto: "Acerto",
};

// o 403 traz o motivo do servidor (spec 113, item 10)
function mensagemDoErro(erro: unknown, padrao: string) {
  return erro instanceof ErroDaApi && erro.status === 403 ? (erro.titulo ?? padrao) : padrao;
}

function EdicaoDaMemoria({ m, aoFechar }: { m: CacoMemoria; aoFechar: () => void }) {
  const editar = useEditarMemoria();
  const [texto, setTexto] = useState(m.texto);
  return (
    <li className="space-y-2 py-2">
      <Input
        aria-label="Texto da memória"
        value={texto}
        maxLength={500}
        onChange={(e) => setTexto(e.target.value)}
      />
      {editar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {mensagemDoErro(editar.error, "Não foi possível salvar. Tente de novo.")}
        </p>
      )}
      <div className="flex gap-2">
        <Button
          className="h-7 text-xs"
          disabled={texto.trim() === "" || editar.isPending}
          onClick={() => editar.mutate({ id: m.id, texto: texto.trim() }, { onSuccess: aoFechar })}
        >
          Salvar
        </Button>
        <Button variante="contorno" className="h-7 text-xs" onClick={aoFechar}>
          Cancelar
        </Button>
      </div>
    </li>
  );
}

function Memoria({ m }: { m: CacoMemoria }) {
  const apagar = useApagarMemoria();
  const [editando, setEditando] = useState(false);
  if (editando) return <EdicaoDaMemoria m={m} aoFechar={() => setEditando(false)} />;
  return (
    <li className="flex items-start gap-2 py-2 text-sm">
      <div className="min-w-0 flex-1">
        <p className="break-words">{m.texto}</p>
        <p className="text-xs text-muted-foreground">{TIPO[m.tipo]}</p>
        {apagar.isError && (
          <p role="alert" className="text-xs text-destructive">
            {mensagemDoErro(apagar.error, "Não foi possível apagar. Tente de novo.")}
          </p>
        )}
      </div>
      {m.podeEditar && (
        <>
          <Button variante="contorno" className="h-7 text-xs" onClick={() => setEditando(true)}>
            Editar
          </Button>
          <Button
            variante="contorno"
            className="h-7 text-xs"
            disabled={apagar.isPending}
            onClick={() => {
              if (window.confirm("O Caco vai esquecer isto. Apagar?")) apagar.mutate(m.id);
            }}
          >
            Apagar
          </Button>
        </>
      )}
    </li>
  );
}

function Grupo({ titulo, itens }: { titulo: string; itens: CacoMemoria[] }) {
  if (itens.length === 0) return null;
  return (
    <div>
      <h4 className="pt-2 text-xs font-medium text-muted-foreground">{titulo}</h4>
      <ul className="divide-y">
        {itens.map((m) => (
          <Memoria key={m.id} m={m} />
        ))}
      </ul>
    </div>
  );
}

// um dono só (spec 108): cliente, pessoa ou, sem nenhum dos dois, o escritório
function donoDaMemoria(m: CacoMemoria) {
  if (m.clienteId !== undefined)
    return "clienteNome" in m && typeof m.clienteNome === "string" ? `Cliente: ${m.clienteNome}` : "Cliente";
  return m.usuarioId === undefined ? "Escritório" : (m.usuarioNome ?? "Pessoa");
}

export function OQueLembra() {
  const q = useMemoriasDoCaco();
  if (q.isPending)
    return (
      <Carregando rotulo="Carregando memórias">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  if (q.isError)
    return <EstadoErro mensagem="Não foi possível ler as memórias." aoTentar={() => void q.refetch()} />;
  if (q.data.length === 0)
    return <EstadoVazio titulo="O Caco ainda não guardou nada. Ele aprende pelas conversas." />;
  const porDono = new Map<string, { titulo: string; itens: CacoMemoria[] }>();
  for (const m of q.data) {
    const chave = m.clienteId ?? m.usuarioId ?? "";
    const grupo = porDono.get(chave) ?? { titulo: donoDaMemoria(m), itens: [] };
    grupo.itens.push(m);
    porDono.set(chave, grupo);
  }
  return (
    <>
      {[...porDono].map(([chave, g]) => (
        <Grupo key={chave} titulo={g.titulo} itens={g.itens} />
      ))}
    </>
  );
}
