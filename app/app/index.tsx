import React from 'react';
import { Redirect } from 'expo-router';

import { Loading } from '@/components/ui';
import { useAuth } from '@/hooks/useAuth';

const Index = () => {
  const { signedIn, loading } = useAuth();
  if (loading) return <Loading />;
  return <Redirect href={signedIn ? '/(tabs)' : '/login'} />;
};

export default Index;
