import { Check } from 'lucide-react';
import Layout from '../components/Layout';
import { useNavigate } from 'react-router-dom';

export default function Pricing() {
  const navigate = useNavigate();

  const plans = [
    {
      name: 'Free',
      price: '$0',
      period: 'forever',
      description: 'Perfect for trying out Kitly',
      features: [
        '10 shortened URLs',
        '1,000 clicks per month',
        'Basic analytics',
        'QR code generation',
        'Link expiration',
      ],
      limitations: [
        'No custom domain',
        'No advanced analytics',
        'No API access',
      ],
      cta: 'Get Started',
      popular: false,
    },
    {
      name: 'Starter',
      price: '$9',
      period: 'per month',
      description: 'Great for individuals and small projects',
      features: [
        '100 shortened URLs',
        '10,000 clicks per month',
        'Advanced analytics dashboard',
        'Click tracking & trends',
        'Location & device insights',
        'Referrer analytics',
        'QR code generation',
        'Link expiration',
        'Priority support',
      ],
      limitations: [
        'No custom domain',
        'No API access',
      ],
      cta: 'Start Free Trial',
      popular: true,
    },
    {
      name: 'Professional',
      price: '$29',
      period: 'per month',
      description: 'For professionals and growing businesses',
      features: [
        '1,000 shortened URLs',
        '100,000 clicks per month',
        'Advanced analytics dashboard',
        'Custom domain support',
        'API access',
        'Branded short links',
        'Team collaboration',
        'Bulk URL shortening',
        'Export analytics data',
        'Priority support',
      ],
      limitations: [],
      cta: 'Start Free Trial',
      popular: false,
    },
    {
      name: 'Enterprise',
      price: 'Custom',
      period: 'contact us',
      description: 'For large organizations with custom needs',
      features: [
        'Unlimited shortened URLs',
        'Unlimited clicks',
        'Advanced analytics dashboard',
        'Multiple custom domains',
        'Full API access',
        'White-label solution',
        'Dedicated account manager',
        'SLA guarantee',
        'Custom integrations',
        '24/7 premium support',
        'On-premise deployment option',
      ],
      limitations: [],
      cta: 'Contact Sales',
      popular: false,
    },
  ];

  const handleCTA = (planName: string) => {
    if (planName === 'Enterprise') {
      // Contact sales action
      window.location.href = 'mailto:sales@kitly.com';
    } else {
      // Navigate to signup/dashboard
      navigate('/register');
    }
  };

  return (
    <Layout>
      <div className="py-12 px-4 sm:px-6 lg:px-8">
        {/* Header */}
        <div className="text-center mb-16">
          <h1 className="text-4xl font-bold text-gray-900 mb-4">
            Simple, Transparent Pricing
          </h1>
          <p className="text-xl text-gray-600 max-w-2xl mx-auto">
            Choose the perfect plan for your needs. All plans include a 14-day free trial.
          </p>
        </div>

        {/* Pricing Cards */}
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-8 max-w-7xl mx-auto">
          {plans.map((plan) => (
            <div
              key={plan.name}
              className={`relative rounded-2xl border-2 ${
                plan.popular
                  ? 'border-indigo-600 shadow-xl scale-105'
                  : 'border-gray-200'
              } bg-white p-8 flex flex-col`}
            >
              {plan.popular && (
                <div className="absolute top-0 right-6 transform -translate-y-1/2">
                  <span className="inline-flex items-center px-4 py-1 rounded-full text-sm font-semibold bg-indigo-600 text-white">
                    Most Popular
                  </span>
                </div>
              )}

              <div className="mb-6">
                <h3 className="text-2xl font-bold text-gray-900 mb-2">
                  {plan.name}
                </h3>
                <p className="text-gray-600 text-sm">{plan.description}</p>
              </div>

              <div className="mb-6">
                <div className="flex items-baseline">
                  <span className="text-5xl font-bold text-gray-900">
                    {plan.price}
                  </span>
                  {plan.price !== 'Custom' && (
                    <span className="ml-2 text-gray-600">/{plan.period}</span>
                  )}
                </div>
              </div>

              <button
                onClick={() => handleCTA(plan.name)}
                className={`w-full py-3 px-6 rounded-lg font-semibold transition mb-8 ${
                  plan.popular
                    ? 'bg-indigo-600 text-white hover:bg-indigo-700'
                    : 'bg-gray-100 text-gray-900 hover:bg-gray-200'
                }`}
              >
                {plan.cta}
              </button>

              <div className="flex-1">
                <div className="space-y-4">
                  <p className="text-sm font-semibold text-gray-900 uppercase tracking-wide">
                    Features
                  </p>
                  {plan.features.map((feature, index) => (
                    <div key={index} className="flex items-start">
                      <Check className="w-5 h-5 text-indigo-600 mr-3 flex-shrink-0 mt-0.5" />
                      <span className="text-gray-700 text-sm">{feature}</span>
                    </div>
                  ))}

                  {plan.limitations.length > 0 && (
                    <>
                      <div className="pt-4 mt-4 border-t border-gray-200">
                        <p className="text-sm font-semibold text-gray-500 uppercase tracking-wide mb-4">
                          Not included
                        </p>
                        {plan.limitations.map((limitation, index) => (
                          <div key={index} className="flex items-start mb-3">
                            <span className="text-gray-400 text-sm">✕ {limitation}</span>
                          </div>
                        ))}
                      </div>
                    </>
                  )}
                </div>
              </div>
            </div>
          ))}
        </div>

        {/* FAQ or Additional Info */}
        <div className="mt-20 max-w-4xl mx-auto">
          <h2 className="text-3xl font-bold text-gray-900 text-center mb-8">
            Frequently Asked Questions
          </h2>
          <div className="space-y-6">
            <div className="bg-white rounded-lg border border-gray-200 p-6">
              <h3 className="text-lg font-semibold text-gray-900 mb-2">
                Can I change plans later?
              </h3>
              <p className="text-gray-600">
                Yes! You can upgrade or downgrade your plan at any time. Changes will be reflected in your next billing cycle.
              </p>
            </div>
            <div className="bg-white rounded-lg border border-gray-200 p-6">
              <h3 className="text-lg font-semibold text-gray-900 mb-2">
                What happens when I exceed my limits?
              </h3>
              <p className="text-gray-600">
                We'll notify you when you're approaching your limits. You can upgrade your plan to continue using the service without interruption.
              </p>
            </div>
            <div className="bg-white rounded-lg border border-gray-200 p-6">
              <h3 className="text-lg font-semibold text-gray-900 mb-2">
                Do you offer refunds?
              </h3>
              <p className="text-gray-600">
                Yes, we offer a 30-day money-back guarantee on all paid plans. No questions asked.
              </p>
            </div>
          </div>
        </div>
      </div>
    </Layout>
  );
}
