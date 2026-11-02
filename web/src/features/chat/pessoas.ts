export type Pessoa = { id: string; nome: string };

export function pessoasDaEquipe(
  itens: { id: string; nome: string }[] | undefined,
  euId: string,
): Pessoa[] {
  return (itens ?? [])
    .filter((pessoa) => pessoa.id !== euId)
    .map((pessoa) => ({
      id: pessoa.id,
      nome: pessoa.nome.trim() === "" ? "Sem nome" : pessoa.nome,
    }));
}
