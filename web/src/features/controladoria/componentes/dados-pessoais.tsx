import type { Pasta } from "../api/pasta";
import type { DoContato } from "./da-rota";
import { CampoQueGrava, type CampoDeTexto } from "./campo-que-grava";
import { ContatosDaPasta } from "./contatos-da-pasta";
import { SeletorDeArea, SeletorDeResponsavel } from "./seletores-da-pasta";

type Tipo = "text" | "date" | "email" | "tel";

// os campos do NM ONE (useClientes.ts:57-79), cada um aparece uma vez (cenários 16 e 18)
const CAMPOS: [CampoDeTexto, string, Tipo?][] = [
  ["nome", "Nome completo"],
  ["cpfCnpj", "CPF/CNPJ"],
  ["nascimento", "Data de nascimento", "date"],
  ["telefone", "Telefone", "tel"],
  ["email", "E-mail", "email"],
  ["rg", "RG"],
  ["estadoCivil", "Estado civil"],
  ["profissao", "Profissão"],
  ["endereco", "Endereço"],
  ["cep", "CEP"],
  ["numeroContrato", "Número do contrato"],
  ["palavrasChave", "Palavras-chave"],
];

// o histórico de ligações de cada contato, que ficava na Visão 360º, mora aqui agora (spec 074)
export function DadosPessoais({
  pasta,
  ligacoes: Historico,
}: {
  pasta: Pasta;
  ligacoes?: DoContato;
}) {
  return (
    <div className="space-y-6">
      <section
        aria-label="Dados pessoais"
        className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3"
      >
        {CAMPOS.map(([campo, rotulo, tipo]) => (
          <CampoQueGrava
            key={campo}
            pasta={pasta}
            campo={campo}
            rotulo={rotulo}
            tipo={tipo}
          />
        ))}
        <SeletorDeArea pasta={pasta} />
        <SeletorDeResponsavel
          pasta={pasta}
          campo="advogadoId"
          rotulo="Advogado responsável"
        />
        <SeletorDeResponsavel
          pasta={pasta}
          campo="estagiarioId"
          rotulo="Estagiário responsável"
        />
      </section>
      <ContatosDaPasta pasta={pasta} />
      {Historico !== undefined &&
        pasta.contatos.map((c) => <Historico key={c.id} contatoId={c.id} />)}
    </div>
  );
}
