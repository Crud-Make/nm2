import { useState } from "react";

import {
  useBuscarNaBiblioteca,
  type ItemBiblioteca,
  type TipoDoItem,
} from "../api/biblioteca";
import { ESTADOS_DO_DOCUMENTO } from "../formatacao";
import { NOMES_DO_TIPO, prontoParaUsar } from "../formatacao-da-biblioteca";
import { ErroDoMenu, LinhaDoMenu } from "./linha-do-menu";

interface Props {
  busca: string;
  aoEscolher: (item: ItemBiblioteca) => void;
}

const TIPOS = Object.entries(NOMES_DO_TIPO) as [TipoDoItem, string][];

// o "@" da caixa: busca na Biblioteca por nome e tipo
export function MenuDaBiblioteca({ busca, aoEscolher }: Props) {
  const [tipo, setTipo] = useState<TipoDoItem | "">("");
  const consulta = useBuscarNaBiblioteca(busca, tipo, true);
  return (
    <div
      aria-label="Itens da Biblioteca"
      className="max-h-80 space-y-1 overflow-y-auto rounded-lg border border-border bg-card p-1 shadow-md"
    >
      <label className="flex items-center gap-2 px-2 py-1 text-sm">
        Tipo
        <select
          className="h-8 rounded-md border border-input bg-card px-2 text-sm"
          value={tipo}
          onChange={(e) => setTipo(tipoEscolhido(e.target.value))}
        >
          <option value="">Todos</option>
          {TIPOS.map(([valor, rotulo]) => (
            <option key={valor} value={valor}>
              {rotulo}
            </option>
          ))}
        </select>
      </label>
      <Conteudo consulta={consulta} aoEscolher={aoEscolher} />
    </div>
  );
}

const tipoEscolhido = (valor: string): TipoDoItem | "" =>
  TIPOS.find(([t]) => t === valor)?.[0] ?? "";

interface PropsDoConteudo {
  consulta: ReturnType<typeof useBuscarNaBiblioteca>;
  aoEscolher: (item: ItemBiblioteca) => void;
}

function Conteudo({ consulta, aoEscolher }: PropsDoConteudo) {
  if (consulta.isPending)
    return <LinhaDoMenu texto="Buscando na Biblioteca…" />;
  if (consulta.isError) {
    return (
      <ErroDoMenu
        mensagem="Não foi possível buscar na Biblioteca."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (consulta.data.length === 0) {
    return (
      <LinhaDoMenu texto="Nada na Biblioteca com esse nome. Os itens entram pela aba Biblioteca." />
    );
  }
  return (
    <ul>
      {consulta.data.map((item) => (
        <li key={item.id}>
          <Opcao item={item} aoEscolher={aoEscolher} />
        </li>
      ))}
    </ul>
  );
}

// documento ou peça ainda sem o texto lido não entra no contexto
function Opcao({
  item,
  aoEscolher,
}: {
  item: ItemBiblioteca;
  aoEscolher: PropsDoConteudo["aoEscolher"];
}) {
  const pronto = prontoParaUsar(item);
  return (
    <button
      type="button"
      disabled={!pronto}
      className="w-full rounded-md px-2 py-1.5 text-left text-sm hover:bg-pairar disabled:opacity-60"
      onClick={() => aoEscolher(item)}
    >
      <span className="block font-medium">{item.nome}</span>
      <span className="block text-muted-foreground">
        {NOMES_DO_TIPO[item.tipo]}
        {!pronto &&
          item.estado !== undefined &&
          ` · ${ESTADOS_DO_DOCUMENTO[item.estado]}`}
      </span>
    </button>
  );
}
