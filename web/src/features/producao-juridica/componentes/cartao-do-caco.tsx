import { useState, type RefObject } from "react";

import { motivoDoCaco } from "../api/caco";
import type { DocumentoProducao } from "../api/tipos";
import { AnexosDoPedido } from "./anexos-do-pedido";
import type { Categoria } from "./categorias";
import { AREAS_JURIDICAS } from "./constantes";
import { Icone, type NomeDoIcone } from "./icones";
import { EscolhaDoCliente, EscolhaDoProcesso } from "./usar-modelo";
import { MAXIMO_DO_PEDIDO, usePedidoAoCaco } from "./use-pedido-ao-caco";

interface Props {
  categoria: Categoria;
  tipoInicial?: string;
  clienteInicial?: string;
  processoInicial?: string;
  campoRef: RefObject<HTMLTextAreaElement | null>;
  aoRedigir: (doc: DocumentoProducao) => void;
}

export function CartaoDoCaco({ categoria: c, campoRef, aoRedigir, ...inicio }: Props) {
  const estado = usePedidoAoCaco({
    categoria: c.valor,
    tipo: inicio.tipoInicial ?? c.tipos[0] ?? "",
    clienteId: inicio.clienteInicial,
    processoId: inicio.processoInicial,
    aoRedigir,
  });
  const { campos, mudar } = estado;
  return (
    <section
      aria-label={c.titulo}
      className="pj-cartao grid gap-6 rounded-2xl p-6 lg:grid-cols-[1fr_auto] lg:px-8 lg:py-7"
    >
      <div className="min-w-0 space-y-5">
        <Titulo categoria={c} />
        <textarea
          ref={campoRef}
          aria-label="Pedido ao Caco"
          name="pedido"
          value={campos.pedido}
          maxLength={MAXIMO_DO_PEDIDO}
          onChange={(e) => mudar.setPedido(e.target.value)}
          placeholder={c.exemplo}
          className="pj-campo min-h-[92px] w-full resize-y rounded-lg px-4 py-3 text-[15px] outline-none placeholder:text-muted-foreground focus-visible:border-[var(--pj-azul-vivo)]"
        />
        <Opcoes categoria={c} estado={estado} />
        <Situacao estado={estado} />
      </div>
      <Vantagens />
    </section>
  );
}

function Titulo({ categoria: c }: { categoria: Categoria }) {
  return (
    <div className="flex gap-5">
      {/* unslop-ignore: pedido do Thiago, spec 090 (ícone de brilho da imagem) */}
      <Icone nome="brilho" classe="size-12 shrink-0 text-[var(--pj-azul-vivo)]" />
      <div>
        <h2 className="text-[26px] leading-tight font-semibold">{c.titulo}</h2>
        <p className="mt-1 max-w-xl text-[15px] text-texto-2">{c.texto}</p>
      </div>
    </div>
  );
}

type Estado = ReturnType<typeof usePedidoAoCaco>;

const SELETOR =
  "h-10 appearance-none rounded-lg bg-transparent pr-7 pl-9 text-sm font-medium outline-none hover:bg-pairar";

function Opcoes({ categoria: c, estado }: { categoria: Categoria; estado: Estado }) {
  const { campos, mudar } = estado;
  const [vincular, setVincular] = useState(campos.clienteId !== "" || campos.processoId !== "");
  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center gap-x-1 gap-y-2">
        <Seletores categoria={c} estado={estado} />
        <AnexosDoPedido anexos={estado.anexos} />
        <button
          type="button"
          aria-expanded={vincular}
          onClick={() => setVincular((v) => !v)}
          className="flex h-10 items-center gap-2 rounded-lg px-2 text-sm font-medium hover:bg-pairar"
        >
          <Icone nome="pessoas" classe="size-5" />
          Cliente ou processo
        </button>
        <BotaoGerar categoria={c} estado={estado} />
      </div>
      {vincular && (
        <div className="grid gap-4 sm:grid-cols-2">
          <EscolhaDoCliente
            id="caco-cliente"
            valor={campos.clienteId}
            aoMudar={mudar.setClienteId}
          />
          <EscolhaDoProcesso
            id="caco-processo"
            valor={campos.processoId}
            aoMudar={mudar.setProcessoId}
          />
        </div>
      )}
    </div>
  );
}

function BotaoGerar({ categoria: c, estado }: { categoria: Categoria; estado: Estado }) {
  return (
    <button
      type="button"
      onClick={estado.gerar}
      disabled={estado.redigir.isPending}
      className="pj-botao ml-auto flex h-12 min-w-[200px] items-center justify-center gap-3 rounded-lg px-6 text-[17px] font-medium disabled:opacity-70"
    >
      <Icone nome="brilho" classe="size-5" />
      {estado.redigir.isPending ? "Redigindo…" : c.gerar}
      <Icone nome="direita" classe="size-5" />
    </button>
  );
}

function Seletores({ categoria: c, estado }: { categoria: Categoria; estado: Estado }) {
  const { campos, mudar } = estado;
  return (
    <>
      <Seletor icone="balanca" rotulo="Área" valor={campos.area} aoMudar={mudar.setArea}>
        <option value="">Selecionar área</option>
        {AREAS_JURIDICAS.map((a) => (
          <option key={a}>{a}</option>
        ))}
      </Seletor>
      <Seletor
        icone={c.icone}
        rotulo="Tipo de documento"
        valor={campos.tipo}
        aoMudar={mudar.setTipo}
      >
        {c.tipos.map((t) => (
          <option key={t}>{t}</option>
        ))}
      </Seletor>
    </>
  );
}

interface SeletorProps {
  icone: NomeDoIcone;
  rotulo: string;
  valor: string;
  aoMudar: (v: string) => void;
  children: React.ReactNode;
}

function Seletor({ icone, rotulo, valor, aoMudar, children }: SeletorProps) {
  return (
    <span className="relative flex items-center">
      <Icone nome={icone} classe="pointer-events-none absolute left-2 size-5" />
      <select
        aria-label={rotulo}
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
        className={SELETOR}
      >
        {children}
      </select>
      <Icone nome="abaixo" classe="pointer-events-none absolute right-2 size-4" />
    </span>
  );
}

function Situacao({ estado }: { estado: Estado }) {
  const { redigir, aviso } = estado;
  if (redigir.isPending) {
    return (
      <p role="status" className="text-sm text-texto-2">
        O Caco está redigindo. Pode levar até 2 minutos; o documento abre sozinho quando ficar
        pronto.
      </p>
    );
  }
  const erro = aviso || estado.anexos.erro || (redigir.isError ? motivoDoCaco(redigir.error) : "");
  if (erro === "") return null;
  return (
    <p role="alert" className="text-sm text-destructive">
      {erro}
    </p>
  );
}

const VANTAGENS: { icone: NomeDoIcone; titulo: string; texto: string }[] = [
  { icone: "raio", titulo: "Redação inteligente", texto: "com jurisprudência atualizada" },
  { icone: "certo", titulo: "Modelos personalizados", texto: "para cada área" },
  { icone: "escudo", titulo: "Mais produtividade", texto: "para sua equipe" },
];

function Vantagens() {
  return (
    <ul className="pj-linha hidden space-y-7 border-l py-2 pl-10 lg:block">
      {VANTAGENS.map((v) => (
        <li key={v.titulo} className="flex items-center gap-4">
          <span className="pj-icone grid size-14 place-items-center rounded-xl">
            <Icone nome={v.icone} classe="size-7" />
          </span>
          <span>
            <span className="block text-[17px] font-medium">{v.titulo}</span>
            <span className="text-sm text-texto-2">{v.texto}</span>
          </span>
        </li>
      ))}
    </ul>
  );
}
