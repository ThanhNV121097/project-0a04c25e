import { Link } from "react-router-dom";
import { T } from "../editable";
import AppShell from "../components/AppShell";
import PageTitle from "../components/PageTitle";
import HomeFigures from "../components/HomeFigures";
import HomeCharts from "../components/HomeCharts";
import HomePanels from "../components/HomePanels";
import Icon from "../components/Icon";
import { useOverviewFigures } from "../lib/overview";
import { BTN } from "../lib/tone";

/** Asked inside the shell, so a visitor who is sent to sign in never calls the figures endpoint. */
function HomeBody() {
  const { data, ready } = useOverviewFigures();
  return (
    <>
      <PageTitle k="pages.home.title" testid="overview-title">
        <Link to="/meetups/new" data-magnetic className={BTN} data-testid="new-meetup">
          <Icon name="plus" size={16} /><T k="pages.home.newMeetup" />
        </Link>
      </PageTitle>
      {/* Not drawn at all until the figures are in: zeros that then change would be read as the answer. */}
      {ready && (
        <div>
          <HomeFigures data={data} />
          <HomeCharts data={data} />
          <HomePanels data={data} />
        </div>
      )}
    </>
  );
}

/** The overview: four figures, the spending line beside who is coming, meetups in progress beside what is next. */
export default function Home() {
  return (
    <AppShell>
      <HomeBody />
    </AppShell>
  );
}
