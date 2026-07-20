import { BrowserRouter, Routes, Route } from "react-router-dom";
import { AuthProvider } from "./context/AuthContext";
import { CartProvider } from "./context/CartContext";
import Navbar from "./components/Navbar";
import Footer from "./components/Footer";
import ChatBot from "./components/ChatBot";
import ProtectedRoute from "./components/ProtectedRoute";

import Home from "./pages/Home";
import ProductList from "./pages/ProductList";
import ProductDetail from "./pages/ProductDetail";
import Cart from "./pages/Cart";
import Checkout from "./pages/Checkout";
import Login from "./pages/Login";
import Register from "./pages/Register";
import ForgotPassword from "./pages/ForgotPassword";
import Profile from "./pages/Profile";
import Orders from "./pages/Orders";
import OrderDetail from "./pages/OrderDetail";
import NotFound from "./pages/NotFound";

import { useState, useRef } from "react";
import YouTube from "react-youtube"; // Đảm bảo đã import thằng này nha Nam

export default function App() {
  const [isMuted, setIsMuted] = useState(true);
  const playerRef = useRef(null);

  // ID bài nhạc của bạn
  const musicId = "nv_2rz5BFDA"; 

  const opts = {
    height: "0",
    width: "0",
    playerVars: {
      autoplay: 1,
      mute: 1,
      loop: 1,
      playlist: musicId, 
    },
  };

  const onPlayerReady = (event) => {
    playerRef.current = event.target;
    event.target.playVideo();
  };

  const toggleMute = () => {
    if (!playerRef.current) return;
    if (isMuted) {
      playerRef.current.unMute();
      setIsMuted(false);
    } else {
      playerRef.current.mute();
      setIsMuted(true);
    }
  };

  return (
    <BrowserRouter>
      <AuthProvider>
        <CartProvider>
          <div className="relative min-h-screen flex flex-col">
            
            {/* 1. Trình phát nhạc ẩn chạy toàn trang */}
            <div className="hidden-youtube-player">
              <YouTube videoId={musicId} opts={opts} onReady={onPlayerReady} />
            </div>

            {/* 2. Cái nút bấm Custom cố định ở góc màn hình - Đi mọi page không bị mất */}
            <div className="fixed bottom-6 right-6 z-50">
              <button
                onClick={toggleMute}
                className={`flex items-center gap-2 px-4 py-2.5 rounded-full font-semibold text-sm shadow-lg transition-all duration-300 ${
                  isMuted 
                    ? "bg-amber text-paper hover:bg-amber-dark animate-pulse" 
                    : "bg-ink text-paper hover:bg-ink-soft"
                }`}
              >
                {isMuted ? (
                  <><span>🔇</span> Bật nhạc nền</>
                ) : (
                  <><span className="animate-spin">🎵</span> Tắt nhạc</>
                )}
              </button>
            </div>

            <ChatBot />

            {/* 3. Toàn bộ Layout và đống Routes nguyên bản của bạn được giữ nguyên vẹn */}
            <Navbar />
            
            <main className="flex-1">
              <Routes>
                <Route path="/" element={<Home />} />
                <Route path="/products" element={<ProductList />} />
                <Route path="/products/:id" element={<ProductDetail />} />
                <Route path="/login" element={<Login />} />
                <Route path="/register" element={<Register />} />
                <Route path="/forgot-password" element={<ForgotPassword />} />

                <Route
                  path="/cart"
                  element={
                    <ProtectedRoute>
                      <Cart />
                    </ProtectedRoute>
                  }
                />
                <Route
                  path="/checkout"
                  element={
                    <ProtectedRoute>
                      <Checkout />
                    </ProtectedRoute>
                  }
                />
                <Route
                  path="/profile"
                  element={
                    <ProtectedRoute>
                      <Profile />
                    </ProtectedRoute>
                  }
                />
                <Route
                  path="/orders"
                  element={
                    <ProtectedRoute>
                      <Orders />
                    </ProtectedRoute>
                  }
                />
                <Route
                  path="/orders/:id"
                  element={
                    <ProtectedRoute>
                      <OrderDetail />
                    </ProtectedRoute>
                  }
                />

                <Route path="*" element={<NotFound />} />
              </Routes>
            </main>
            
            <Footer />
          </div>
        </CartProvider>
      </AuthProvider>
    </BrowserRouter>      
  );
}
