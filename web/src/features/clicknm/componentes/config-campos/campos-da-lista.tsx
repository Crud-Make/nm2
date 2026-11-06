import { useState } from "react";

import { Button } from "@/ui/button";

import { useCamposDaLista } from "../../api/campos-valores";
import { useCamposDoEscritorio, useEscritasDeCampo, type CampoEmVigor } from "../../api/campos";
import type { Espaco, Lista } from "../../api/tipos";
import { CabecalhoDoCadastro, ListaDoCadastro } from "../cadastros/partes-do-cadastro";
import { ErroPerto, mensagemDoErro } from "../erro-perto";
import { ROTULO_DA_ORIGEM, ROTULO_DO_TIPO_CAMPO, rotuloDoSeletor } from "./config";
import { EditorDoCampo } from "./editor-do-campo";

interface Props {
  lista: Lista;
  espacos: readonly Espaco[];
  aoFechar: () => void;
}

// os campos em vigor na lista, com a origem; só o acrescentado sai desta lista
export function CamposDaLista(p: Props) {
  const emVigor = useCamposDaLista(p.lista.id);
  const escritas = useEscritasDeCampo();
  const erro = escritas.acrescentar.error ?? escritas.tirar.error;
  return (
    <section aria-label={`Campos de ${p.lista.nome}`} className="flex max-w-2xl flex-col gap-4">
      <CabecalhoDoCadastro titulo={`Campos de ${p.lista.nome}`} aoFechar={p.aoFechar} />
      <ListaDoCadastro
        consulta={emVigor}
        carregando="Carregando os campos da lista"
        erro="Não foi possível carregar os campos desta lista. Confira a conexão e tente de novo."
        vazio="Nenhum campo vale nesta lista ainda."
      >
        {(itens) =>
          itens.map((c) => (
            <LinhaDoCampo
              key={c.id}
              campo={c}
              ocupado={escritas.tirar.isPending}
              aoTirar={() => escritas.tirar.mutate({ listaId: p.lista.id, campoId: c.id })}
            />
          ))
        }
      </ListaDoCadastro>
      <ErroPerto texto={mensagemDoErro(erro)} />
      <Acrescimos {...p} emVigor={emVigor.data ?? []} escritas={escritas} />
    </section>
  );
}

// "Adicionar existente" e "Criar campo nesta lista"; o campo criado aqui vale desta lista para baixo
function Acrescimos(
  p: Props & { emVigor: readonly CampoEmVigor[]; escritas: ReturnType<typeof useEscritasDeCampo> },
) {
  const [criando, setCriando] = useState(false);
  const { acrescentar } = p.escritas;
  if (criando) {
    return (
      <EditorDoCampo
        donoFixo={{ tipo: "lista", id: p.lista.id }}
        espacos={p.espacos}
        aoFechar={() => setCriando(false)}
      />
    );
  }
  return (
    <div className="flex flex-wrap items-center gap-2">
      <AdicionarExistente
        emVigor={p.emVigor}
        ocupado={acrescentar.isPending}
        aoAdicionar={(campoId) => acrescentar.mutate({ listaId: p.lista.id, campoId })}
      />
      <Button variante="contorno" className="h-8" onClick={() => setCriando(true)}>
        Criar campo nesta lista
      </Button>
    </div>
  );
}

function LinhaDoCampo(p: { campo: CampoEmVigor; ocupado: boolean; aoTirar: () => void }) {
  const { campo } = p;
  return (
    <li className="flex h-10 items-center gap-3 border-b px-3 text-[13px] last:border-b-0">
      <span className="min-w-0 flex-1 truncate font-medium">{campo.nome}</span>
      <span className="text-xs text-muted-foreground">{ROTULO_DO_TIPO_CAMPO[campo.tipo]}</span>
      <span className="w-24 text-xs text-texto-2">{ROTULO_DA_ORIGEM[campo.origem]}</span>
      {campo.origem === "adicionado" && (
        <button
          type="button"
          aria-label={`Tirar ${campo.nome} desta lista`}
          disabled={p.ocupado}
          onClick={p.aoTirar}
          className="text-xs text-muted-foreground hover:text-foreground"
        >
          Tirar desta lista
        </button>
      )}
    </li>
  );
}

// qualquer campo do escritório que ainda não vale aqui
function AdicionarExistente(p: {
  emVigor: readonly CampoEmVigor[];
  ocupado: boolean;
  aoAdicionar: (campoId: string) => void;
}) {
  const campos = useCamposDoEscritorio(false);
  const ja = new Set(p.emVigor.map((c) => c.id));
  const livres = (campos.data ?? []).filter((c) => !ja.has(c.id));
  return (
    <select
      aria-label="Adicionar existente"
      value=""
      disabled={p.ocupado || livres.length === 0}
      onChange={(e) => p.aoAdicionar(e.target.value)}
      className="h-8 rounded-md border border-input bg-card px-2 text-[13px]"
    >
      <option value="">
        {rotuloDoSeletor(
          campos,
          livres.length,
          "Nenhum outro campo para adicionar",
          "Adicionar existente",
        )}
      </option>
      {livres.map((c) => (
        <option key={c.id} value={c.id}>
          {c.nome} ({ROTULO_DO_TIPO_CAMPO[c.tipo]})
        </option>
      ))}
    </select>
  );
}
