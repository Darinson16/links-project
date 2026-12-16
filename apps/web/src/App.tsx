import AddCategoryForm from "./components/categories/AddCategoryForm";
import AddLinkForm from "./components/links/AddLinkForm";
import LinksList from "./components/LinksList";
import Title from "./components/Title";

export default function App() {
  return (
    <section className="m-5 flex flex-col items-center">
      <div className="text-center">
        <Title className="mb-2">Links 🔗</Title>
        <div className="flex justify-center p-2">
          <AddLinkForm />
          <AddCategoryForm />
        </div>
      </div>
      <LinksList />
    </section>
  );
}
