import React from 'react';
import { BrowserRouter, Routes, Route } from 'react-router-dom';
import { Dashboard } from './features/torrents/Dashboard';
import {Authentication} from "./features/auth/Authentication.tsx";
import {Profile} from "./features/profile/Profile.tsx";
import {OtherUserProfile} from "./features/profile/OtherUserProfile.tsx";
import {PacketInspector} from "@/features/packetInspector/PacketInspector.tsx";
import {Storefront} from "@/features/storefront/Storefront.tsx";
import {TorrentVerifier} from "@/features/verifier/TorrentVerifier.tsx";

export const App: React.FC = () => {
  return (
      <BrowserRouter>
        <Routes>
          <Route path="/" element={renderAuthentication()} />
          <Route path="/dashboard" element={renderDashboard()} />
          <Route path="/profile" element={renderUserProfile()}/>
          <Route path="/profile/:publicKey" element={renderOtherUserProfile()}/>
          <Route path="/inspector" element={renderPackageInspector()} />
          <Route path="/verify" element={renderTorrentVerifier()} />
          <Route path="/store" element={renderStorefront()} />
        </Routes>
      </BrowserRouter>
  );
};

const renderAuthentication = (): React.ReactElement => {
  return <Authentication/>;
};

const renderDashboard = (): React.ReactElement => {
  return <Dashboard />;
};

const renderUserProfile = () : React.ReactElement => {
    return <Profile />;
}

const renderOtherUserProfile = () : React.ReactElement => {
    return <OtherUserProfile />;
}

const renderPackageInspector = () : React.ReactElement => {
    return <PacketInspector />;
}

const renderStorefront = () : React.ReactElement => {
    return <Storefront />;
}

const renderTorrentVerifier = () : React.ReactElement => {
    return <TorrentVerifier />;
}
