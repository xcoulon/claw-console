import { useState } from 'react';
import {
  Page,
  Masthead,
  MastheadMain,
  MastheadBrand,
  PageSidebar,
  PageSidebarBody,
  PageSection,
  Nav,
  NavList,
  NavItem,
  Title,
  MastheadToggle,
  PageToggleButton,
} from '@patternfly/react-core';
import { ConfigurationForm } from './ConfigurationForm';

// Main application shell using PatternFly Page component
// Page provides responsive layout with masthead, sidebar, and content area
export const AppShell = () => {
  // Track current page for navigation - no router needed for single page
  const [currentPage, setCurrentPage] = useState('configuration');

  const Header = (
    <Masthead>
      <MastheadMain>
        <MastheadToggle>
          <PageToggleButton isHamburgerButton aria-label="Global navigation" />
        </MastheadToggle>
        <MastheadBrand>
          <img
            src="/red-hat-logo.svg"
            alt="Red Hat"
            width={180}
            height={90}
          />
        </MastheadBrand>
      </MastheadMain>
    </Masthead>
  );

  const Sidebar = (
    <PageSidebar>
      <PageSidebarBody>
        <Nav>
          <NavList>
            <NavItem
              itemId="configuration"
              isActive={currentPage === 'configuration'}
              onClick={() => setCurrentPage('configuration')}
            >
              Configuration
            </NavItem>
          </NavList>
        </Nav>
      </PageSidebarBody>
    </PageSidebar>
  );

  return (
    <Page masthead={Header} sidebar={Sidebar} isContentFilled={true} isManagedSidebar={true}>
      {/* Page Header - section with page title */}
      <PageSection>
          <Title headingLevel="h1" size="2xl">
            {currentPage === 'configuration' && 'Configuration'}
          </Title>
      </PageSection>

      {/* Body Section - main content area fills available vertical space */}
      <PageSection isFilled>
        {currentPage === 'configuration' && <ConfigurationForm />}
      </PageSection>
    </Page>
  );
};
