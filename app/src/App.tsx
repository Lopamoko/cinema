import { useEffect } from 'react';
import { init } from '@noriginmedia/norigin-spatial-navigation';
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import Login from './pages/Login/Login';
import Home from './pages/Home/Home';
import Detail from './pages/Detail/Detail';
import Player from './pages/Player/Player';
import Profile from './pages/Profile/Profile';
import { usePlatform } from './hooks/usePlatform';
import { SearchProvider } from './components/search/SearchProvider';

function ShellInner() {
  usePlatform();
  return (
    <Routes>
      <Route path="/" element={<Home />} />
      <Route path="/login" element={<Login />} />
      <Route path="/title/:id" element={<Detail />} />
      <Route path="/watch/:id" element={<Player />} />
      <Route path="/profile" element={<Profile />} />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}

export function App() {
  useEffect(() => {
    init({
      debug: false,
      visualDebug: false,
    });
  }, []);

  return (
    <BrowserRouter>
      <SearchProvider>
        <ShellInner />
      </SearchProvider>
    </BrowserRouter>
  );
}

export default App;
